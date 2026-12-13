package planner

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

type disabledAutomationsService struct {
	*fakeService
	tags []githubapi.AgentAutomationTag
}

func (s disabledAutomationsService) GetAutomationConfiguration(context.Context, githubapi.Repository) (githubapi.AutomationConfiguration, error) {
	return githubapi.AutomationConfiguration{}, nil
}

func (s disabledAutomationsService) ListAgentAutomationTags(context.Context, githubapi.Repository) (githubapi.AgentAutomationTagList, error) {
	return githubapi.AgentAutomationTagList{Tags: s.tags}, nil
}

func (s disabledAutomationsService) CreateAgentAutomationTag(context.Context, githubapi.Repository, string, string, string) (githubapi.AgentAutomationTag, error) {
	return githubapi.AgentAutomationTag{}, errors.New("unexpected create")
}

func (s disabledAutomationsService) UpdateAgentAutomationTag(context.Context, githubapi.Repository, githubapi.AgentAutomationTag) (githubapi.AgentAutomationTag, error) {
	return githubapi.AgentAutomationTag{}, errors.New("unexpected update")
}

func (s disabledAutomationsService) ListAgentAutomations(context.Context, githubapi.Repository) (githubapi.AgentAutomationsList, error) {
	return githubapi.AgentAutomationsList{}, nil
}

func (s disabledAutomationsService) SetAgentAutomationTag(context.Context, githubapi.Repository, string, string, string) (githubapi.AgentAutomationMembership, error) {
	return githubapi.AgentAutomationMembership{}, errors.New("unexpected attach")
}

func TestReconcileTagsRequiresCapabilityOnlyForWrites(t *testing.T) {
	t.Parallel()
	service := disabledAutomationsService{fakeService: &fakeService{}, tags: []githubapi.AgentAutomationTag{{ID: "1", Name: "Release", Version: "v1"}}}
	plan := &Plan{}
	if err := reconcileTags(context.Background(), service, githubapi.Repository{}, []config.AutomationTagConfig{{ID: "1", Name: "Release"}}, plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.Changes) != 1 || plan.Changes[0].State != ChangeNoop {
		t.Fatalf("plan = %#v", plan.Changes)
	}
	if err := reconcileTags(context.Background(), service, githubapi.Repository{}, []config.AutomationTagConfig{{Name: "New"}}, &Plan{}); err == nil {
		t.Fatal("pending create accepted while automations are disabled")
	}
}

func TestApplyTagFailureOnNewRepositoryStillAppliesRulesets(t *testing.T) {
	t.Parallel()
	service := &recordingService{fakeService: fakeService{
		repository:       githubapi.RepositoryInfo{ID: 1, Visibility: "public"},
		getRepositoryErr: &githubapi.APIError{StatusCode: 404},
	}}
	engine, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	_, err = engine.Apply(context.Background(), &config.Config{
		SchemaVersion: config.CurrentSchemaVersion,
		Repository:    config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public", Create: true},
		Agents:        &config.AgentsConfig{AutomationTags: []config.AutomationTagConfig{{Name: "Release"}}},
		Rulesets: []config.RulesetConfig{{
			Name: "protect-main", Enforcement: "active", Target: "branch", Include: []string{"~DEFAULT_BRANCH"},
			Rules: []config.RulesetRule{{Type: "deletion"}},
		}},
	}, Options{})
	if err == nil {
		t.Fatal("expected the unavailable automation tag API to fail apply")
	}
	if !slices.Contains(service.mutations, "ruleset") {
		t.Fatalf("ruleset was not applied: %v (%v)", service.mutations, err)
	}
}
