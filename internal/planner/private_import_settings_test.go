package planner

import (
	"context"
	"strings"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/githubapi"
	"github.com/kkamegawa/gh-repospec/internal/importer"
)

type privateImportService struct {
	*repositorySettingsMemory
}

var _ importer.Reader = (*privateImportService)(nil)

func (*privateImportService) ListActionsSecrets(context.Context, githubapi.Repository) (githubapi.SecretList, error) {
	return githubapi.SecretList{}, nil
}

func (*privateImportService) ListAgentSecrets(context.Context, githubapi.Repository) (githubapi.SecretList, error) {
	return githubapi.SecretList{}, nil
}

func (*privateImportService) ListAgentAutomationTags(context.Context, githubapi.Repository) (githubapi.AgentAutomationTagList, error) {
	return githubapi.AgentAutomationTagList{}, nil
}

func (*privateImportService) GetRuleset(context.Context, githubapi.Repository, int64) (githubapi.Ruleset, error) {
	return githubapi.Ruleset{}, nil
}

func (*privateImportService) ListEnvironmentSecrets(context.Context, githubapi.Repository, string) (githubapi.SecretList, error) {
	return githubapi.SecretList{}, nil
}

func (*privateImportService) ListAgentAutomations(context.Context, githubapi.Repository) (githubapi.AgentAutomationsList, error) {
	return githubapi.AgentAutomationsList{}, nil
}

func TestPrivateImportSettingsPlanAndApplySkipInteractionAPIs(t *testing.T) {
	t.Parallel()
	service := &privateImportService{repositorySettingsMemory: newRepositorySettingsMemory()}
	service.vulnerabilityAlertsEnabled = true
	service.oidc.UseDefault = true
	service.codeQLDefaultSetup.State = "not-configured"
	service.aiScan.PRScan = "disabled"
	repository := githubapi.Repository{Owner: "octo", Name: "private"}
	service.repository = githubapi.RepositoryInfo{
		ID: 1, Private: true, Visibility: "private", DefaultBranch: "main",
		Owner: githubapi.Owner{Login: "octo", Type: "User"},
	}

	imported, err := importer.Import(t.Context(), service, repository)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	importedSettings := imported.Config.Settings
	if importedSettings == nil {
		t.Fatal("Import() Settings = nil, want settings returned")
	}
	if importedSettings.InteractionLimit != nil || importedSettings.PullRequestCreationCap != nil {
		t.Fatalf("Import() interaction settings = %#v and %#v, want both omitted", importedSettings.InteractionLimit, importedSettings.PullRequestCreationCap)
	}

	engine, err := New(service)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := engine.Build(t.Context(), &imported.Config, Options{})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	for _, change := range plan.Changes {
		if change.State == ChangeBlocked {
			t.Errorf("unexpected blocked change: %#v", change)
		}
		if change.Resource == "settings.interactionLimit" || strings.HasPrefix(change.Resource, "settings.pullRequestCreationCap") {
			t.Fatalf("plan contains interaction settings change: %#v", change)
		}
	}

	if _, err := engine.Apply(t.Context(), &imported.Config, Options{}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if service.interactionReads != 0 || service.interactionWrites != 0 {
		t.Fatalf("interaction API calls = %d reads, %d writes, want none", service.interactionReads, service.interactionWrites)
	}
}
