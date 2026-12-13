package planner

import (
	"context"
	"strings"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

type policyTestService struct {
	Service
	live    []githubapi.ActionsPolicy
	updated []githubapi.ActionsPolicy
	ids     []int64
}

func (s *policyTestService) ListActionsPolicies(context.Context, githubapi.Repository) ([]githubapi.ActionsPolicy, error) {
	return s.live, nil
}
func (s *policyTestService) CreateActionsPolicy(_ context.Context, _ githubapi.Repository, p githubapi.ActionsPolicy) (githubapi.ActionsPolicy, error) {
	s.updated = append(s.updated, p)
	return p, nil
}
func (s *policyTestService) UpdateActionsPolicy(_ context.Context, _ githubapi.Repository, id int64, p githubapi.ActionsPolicy) (githubapi.ActionsPolicy, error) {
	s.ids = append(s.ids, id)
	s.updated = append(s.updated, p)
	return p, nil
}

func TestReconcilePoliciesBlocksAmbiguousRepositoryName(t *testing.T) {
	s := &policyTestService{live: []githubapi.ActionsPolicy{{ID: 1, Name: "lock", SourceType: "Repository"}, {ID: 2, Name: "lock", SourceType: "Repository"}}}
	err := reconcilePolicies(context.Background(), s, githubapi.Repository{Owner: "o", Name: "r"}, &config.ActionsConfig{Policies: []config.ActionsPolicyConfig{{Name: "lock", Enforcement: "active", Rules: []config.RulesetRule{{Type: "require_lockfile"}}}}}, nil)
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("error = %v", err)
	}
	if len(s.updated) != 0 {
		t.Fatalf("writes = %v", s.updated)
	}
}

func TestReconcilePoliciesIgnoresInheritedAndMergesWithoutLoss(t *testing.T) {
	desired := &config.ActionsConfig{Policies: []config.ActionsPolicyConfig{{Name: "lock", Enforcement: "active", WorkflowPath: &config.ActionsPolicyWorkflowPath{Include: []string{".github/workflows/**"}}, Rules: []config.RulesetRule{{Type: "require_lockfile"}}}}}
	org := githubapi.ActionsPolicy{ID: 90, Name: "lock", SourceType: "Organization", Enforcement: "disabled", Rules: []map[string]any{{"type": "restrict_action_events", "parameters": map[string]any{"allowed_events": []any{"push"}}}}}
	if err := reconcilePolicies(context.Background(), &policyTestService{live: []githubapi.ActionsPolicy{org}}, githubapi.Repository{}, desired, nil); err != nil {
		t.Fatal(err)
	}
	service := &policyTestService{live: []githubapi.ActionsPolicy{{ID: 7, Name: "lock", SourceType: "Repository", Enforcement: "active", Rules: []map[string]any{{"type": "restrict_action_events", "parameters": map[string]any{"allowed_events": []any{"push"}}}}}}}
	if err := reconcilePolicies(context.Background(), service, githubapi.Repository{}, desired, nil); err != nil {
		t.Fatal(err)
	}
	if len(service.updated) != 1 || service.ids[0] != 7 {
		t.Fatalf("updates=%v ids=%v", service.updated, service.ids)
	}
	p := service.updated[0]
	if len(p.Rules) != 2 || p.Rules[0]["type"] != "restrict_action_events" || p.Conditions["workflow_path"] == nil {
		t.Fatalf("merged payload lost existing rule or omitted workflow condition: %#v", p)
	}
}

func TestReconcilePoliciesOmittedWorkflowAndConvergence(t *testing.T) {
	live := githubapi.ActionsPolicy{ID: 5, Name: "lock", SourceType: "Repository", Enforcement: "active", Conditions: map[string]any{"workflow_path": map[string]any{"include": []any{"ci.yml"}, "exclude": []any{}}}, Rules: []map[string]any{{"type": "require_lockfile"}}}
	desired := &config.ActionsConfig{Policies: []config.ActionsPolicyConfig{{Name: "lock", Enforcement: "active", Rules: []config.RulesetRule{{Type: "require_lockfile"}}}}}
	service := &policyTestService{live: []githubapi.ActionsPolicy{live}}
	plan := &Plan{Repository: githubapi.Repository{Owner: "o", Name: "r"}, Exists: true}
	if err := reconcilePolicies(context.Background(), service, plan.Repository, desired, plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.Changes) != 1 || plan.Changes[0].State != ChangeNoop {
		t.Fatalf("plan = %#v", plan.Changes)
	}
	if err := reconcilePolicies(context.Background(), service, plan.Repository, desired, nil); err != nil {
		t.Fatal(err)
	}
	if len(service.updated) != 0 {
		t.Fatalf("converged policy was rewritten: %#v", service.updated)
	}
}
