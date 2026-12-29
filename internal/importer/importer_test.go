package importer

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
	"gopkg.in/yaml.v3"
)

// fakeReader is a small, fully scriptable Reader. Every field defaults to a
// zero value that succeeds with an empty result, so a test only sets what it
// exercises.
type fakeReader struct {
	repository                githubapi.RepositoryInfo
	getRepositoryErr          error
	immutableReleases         githubapi.ImmutableReleases
	pages                     githubapi.PagesSite
	getPagesErr               error
	interactionReads          int
	interactionLimit          githubapi.RepositoryInteractionLimit
	interactionLimitErr       error
	copilotCodeReview         githubapi.CopilotCodeReviewSettings
	copilotCodeReviewErr      error
	creationCap               githubapi.PullRequestCreationCap
	creationCapErr            error
	creationCapBypasses       []githubapi.InteractionBypassUser
	creationCapBypassErr      error
	webhooks                  []githubapi.RepositoryWebhook
	autolinks                 []githubapi.Autolink
	deployKeys                []githubapi.DeployKey
	collaborators             []githubapi.Collaborator
	teams                     []githubapi.RepositoryTeam
	customProperties          []githubapi.CustomPropertyValue
	protectedBranches         []githubapi.Branch
	branchProtections         map[string]map[string]any
	branchProtectionErr       map[string]error
	signatureErr              map[string]error
	labels                    []githubapi.Label
	milestones                []githubapi.Milestone
	rulesets                  []githubapi.Ruleset
	rulesetDetail             map[int64]githubapi.Ruleset
	getRulesetErr             error
	actionsPermissions        githubapi.ActionsPermissions
	selectedActions           githubapi.SelectedActions
	oidcCustomization         githubapi.OIDCSubjectCustomization
	workflowPerms             githubapi.DefaultWorkflowPermissions
	forkApproval              githubapi.ForkPullRequestApproval
	workflowAccess            githubapi.WorkflowRepositoryAccess
	getForkApprovalErr        error
	actionVariables           githubapi.ActionVariableList
	actionSecrets             githubapi.SecretList
	environments              []githubapi.Environment
	environmentPolicies       map[string][]githubapi.EnvironmentBranchPolicy
	deploymentProtectionRules map[string][]githubapi.DeploymentProtectionRule
	environmentSecrets        map[string]githubapi.SecretList
	vulnAlertsEnabled         bool
	securityFixes             bool
	privateVR                 bool
	codeQL                    githubapi.CodeQLDefaultSetupStatus
	getCodeQLErr              error
	aiScan                    githubapi.AIScanSetting
	getAIScanErr              error
	agentVariables            githubapi.AgentVariableList
	agentSecrets              githubapi.SecretList
	agentAutomationTags       githubapi.AgentAutomationTagList
	agentAutomationTagsErr    error
	agentAutomations          githubapi.AgentAutomationsList
	agentAutomationsErr       error
}

func (f *fakeReader) GetRepository(context.Context, githubapi.Repository) (githubapi.RepositoryInfo, error) {
	return f.repository, f.getRepositoryErr
}
func (f *fakeReader) GetImmutableReleases(context.Context, githubapi.Repository) (githubapi.ImmutableReleases, error) {
	return f.immutableReleases, nil
}
func (f *fakeReader) GetPages(context.Context, githubapi.Repository) (githubapi.PagesSite, error) {
	return f.pages, f.getPagesErr
}
func (f *fakeReader) GetRepositoryInteractionLimit(context.Context, githubapi.Repository) (githubapi.RepositoryInteractionLimit, error) {
	f.interactionReads++
	return f.interactionLimit, f.interactionLimitErr
}
func (f *fakeReader) GetCopilotCodeReviewSettings(context.Context, githubapi.Repository) (githubapi.CopilotCodeReviewSettings, error) {
	return f.copilotCodeReview, f.copilotCodeReviewErr
}
func (f *fakeReader) GetPullRequestCreationCap(context.Context, githubapi.Repository) (githubapi.PullRequestCreationCap, error) {
	f.interactionReads++
	return f.creationCap, f.creationCapErr
}
func (f *fakeReader) ListPullRequestCreationCapBypassUsers(context.Context, githubapi.Repository) ([]githubapi.InteractionBypassUser, error) {
	f.interactionReads++
	return f.creationCapBypasses, f.creationCapBypassErr
}
func (f *fakeReader) ListWebhooks(context.Context, githubapi.Repository) ([]githubapi.RepositoryWebhook, error) {
	return f.webhooks, nil
}
func (f *fakeReader) ListAutolinks(context.Context, githubapi.Repository) ([]githubapi.Autolink, error) {
	return f.autolinks, nil
}
func (f *fakeReader) ListDeployKeys(context.Context, githubapi.Repository) ([]githubapi.DeployKey, error) {
	return f.deployKeys, nil
}
func (f *fakeReader) ListCollaborators(context.Context, githubapi.Repository) ([]githubapi.Collaborator, error) {
	return f.collaborators, nil
}
func (f *fakeReader) ListRepositoryTeams(context.Context, githubapi.Repository) ([]githubapi.RepositoryTeam, error) {
	return f.teams, nil
}
func (f *fakeReader) GetCustomPropertyValues(context.Context, githubapi.Repository) ([]githubapi.CustomPropertyValue, error) {
	return f.customProperties, nil
}
func (f *fakeReader) ListProtectedBranches(context.Context, githubapi.Repository) ([]githubapi.Branch, error) {
	return f.protectedBranches, nil
}
func (f *fakeReader) GetBranchProtection(_ context.Context, _ githubapi.Repository, branch string) (map[string]any, error) {
	return f.branchProtections[branch], f.branchProtectionErr[branch]
}
func (f *fakeReader) GetRequiredSignatures(_ context.Context, _ githubapi.Repository, branch string) (bool, error) {
	return false, f.signatureErr[branch]
}
func (f *fakeReader) ListLabels(context.Context, githubapi.Repository) ([]githubapi.Label, error) {
	return f.labels, nil
}
func (f *fakeReader) ListMilestones(context.Context, githubapi.Repository) ([]githubapi.Milestone, error) {
	return f.milestones, nil
}
func (f *fakeReader) ListRulesets(context.Context, githubapi.Repository) ([]githubapi.Ruleset, error) {
	return f.rulesets, nil
}
func (f *fakeReader) GetRuleset(_ context.Context, _ githubapi.Repository, id int64) (githubapi.Ruleset, error) {
	if f.getRulesetErr != nil {
		return githubapi.Ruleset{}, f.getRulesetErr
	}
	return f.rulesetDetail[id], nil
}
func (f *fakeReader) GetActionsPermissions(context.Context, githubapi.Repository) (githubapi.ActionsPermissions, error) {
	return f.actionsPermissions, nil
}
func (f *fakeReader) GetSelectedActions(context.Context, githubapi.Repository) (githubapi.SelectedActions, error) {
	return f.selectedActions, nil
}
func (f *fakeReader) GetOIDCSubjectCustomization(context.Context, githubapi.Repository) (githubapi.OIDCSubjectCustomization, error) {
	return f.oidcCustomization, nil
}
func (f *fakeReader) GetDefaultWorkflowPermissions(context.Context, githubapi.Repository) (githubapi.DefaultWorkflowPermissions, error) {
	return f.workflowPerms, nil
}
func (f *fakeReader) GetForkPullRequestApproval(context.Context, githubapi.Repository) (githubapi.ForkPullRequestApproval, error) {
	return f.forkApproval, f.getForkApprovalErr
}
func (f *fakeReader) GetWorkflowRepositoryAccess(context.Context, githubapi.Repository) (githubapi.WorkflowRepositoryAccess, error) {
	// GitHub answers 422 for a public repository, so the fake does too: a
	// test can then only pass if the importer skips the read.
	if !f.repository.Private && f.repository.Visibility != "internal" {
		return githubapi.WorkflowRepositoryAccess{}, &githubapi.APIError{StatusCode: 422, Method: "GET", Message: "Access policy only applies to internal and private repositories"}
	}
	return f.workflowAccess, nil
}
func (f *fakeReader) ListActionVariables(context.Context, githubapi.Repository) (githubapi.ActionVariableList, error) {
	return f.actionVariables, nil
}
func (f *fakeReader) ListActionsSecrets(context.Context, githubapi.Repository) (githubapi.SecretList, error) {
	return f.actionSecrets, nil
}
func (f *fakeReader) ListEnvironments(context.Context, githubapi.Repository) ([]githubapi.Environment, error) {
	return f.environments, nil
}
func (f *fakeReader) ListEnvironmentBranchPolicies(_ context.Context, _ githubapi.Repository, name string) ([]githubapi.EnvironmentBranchPolicy, error) {
	return f.environmentPolicies[name], nil
}
func (f *fakeReader) ListDeploymentProtectionRules(_ context.Context, _ githubapi.Repository, name string) ([]githubapi.DeploymentProtectionRule, error) {
	return f.deploymentProtectionRules[name], nil
}
func (f *fakeReader) ListEnvironmentSecrets(_ context.Context, _ githubapi.Repository, name string) (githubapi.SecretList, error) {
	return f.environmentSecrets[name], nil
}
func (f *fakeReader) GetVulnerabilityAlertsEnabled(context.Context, githubapi.Repository) (bool, error) {
	return f.vulnAlertsEnabled, nil
}
func (f *fakeReader) GetAutomatedSecurityFixesEnabled(context.Context, githubapi.Repository) (bool, error) {
	return f.securityFixes, nil
}
func (f *fakeReader) GetPrivateVulnerabilityReportingEnabled(context.Context, githubapi.Repository) (bool, error) {
	return f.privateVR, nil
}
func (f *fakeReader) GetCodeQLDefaultSetup(context.Context, githubapi.Repository) (githubapi.CodeQLDefaultSetupStatus, error) {
	return f.codeQL, f.getCodeQLErr
}
func (f *fakeReader) GetAIScan(context.Context, githubapi.Repository) (githubapi.AIScanSetting, error) {
	return f.aiScan, f.getAIScanErr
}
func (f *fakeReader) ListAgentVariables(context.Context, githubapi.Repository) (githubapi.AgentVariableList, error) {
	return f.agentVariables, nil
}
func (f *fakeReader) ListAgentSecrets(context.Context, githubapi.Repository) (githubapi.SecretList, error) {
	return f.agentSecrets, nil
}
func (f *fakeReader) ListAgentAutomationTags(context.Context, githubapi.Repository) (githubapi.AgentAutomationTagList, error) {
	return f.agentAutomationTags, f.agentAutomationTagsErr
}
func (f *fakeReader) ListAgentAutomations(context.Context, githubapi.Repository) (githubapi.AgentAutomationsList, error) {
	return f.agentAutomations, f.agentAutomationsErr
}

var _ Reader = (*fakeReader)(nil)

func newFakeReader() *fakeReader {
	return &fakeReader{
		repository:          githubapi.RepositoryInfo{Visibility: "public"},
		rulesetDetail:       map[int64]githubapi.Ruleset{},
		getPagesErr:         &githubapi.APIError{StatusCode: 404, Method: "GET", Path: "/pages"},
		branchProtections:   map[string]map[string]any{},
		branchProtectionErr: map[string]error{},
		signatureErr:        map[string]error{},
		oidcCustomization:   githubapi.OIDCSubjectCustomization{UseDefault: true},
		codeQL:              githubapi.CodeQLDefaultSetupStatus{State: "not-configured"},
		aiScan:              githubapi.AIScanSetting{PRScan: "disabled"},
	}
}

func TestImportHandlesRulesetOnlyProtectedBranchesAndDisabledSignatures(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.protectedBranches = []githubapi.Branch{{Name: "main", Protected: true}, {Name: "release", Protected: true}}
	reader.branchProtectionErr["main"] = &githubapi.APIError{StatusCode: 404, Method: "GET"}
	reader.branchProtections["release"] = map[string]any{"required_linear_history": map[string]any{"enabled": true}}
	reader.signatureErr["release"] = &githubapi.APIError{StatusCode: 404, Method: "GET"}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatalf("Import() error = %v, want ruleset-only branch protection and disabled signatures accepted", err)
	}
	if got := len(result.Config.Settings.BranchProtections); got != 1 {
		t.Fatalf("imported classic branch protections = %d, want only the classic-protected branch", got)
	}
	protection := result.Config.Settings.BranchProtections[0]
	if protection.Branch != "release" || protection.RequireSignedCommits == nil || *protection.RequireSignedCommits {
		t.Fatalf("imported branch protection = %#v, want release with required signatures disabled", protection)
	}
}

func TestImportMapsCustomEnvironmentProtectionRules(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.environments = []githubapi.Environment{{Name: "production"}}
	reader.deploymentProtectionRules = map[string][]githubapi.DeploymentProtectionRule{
		"production": {
			{ID: 4, Enabled: true, App: struct {
				ID   int64  `json:"id"`
				Slug string `json:"slug"`
			}{ID: 10, Slug: "release-approval"}},
			{ID: 5, Enabled: true, App: struct {
				ID   int64  `json:"id"`
				Slug string `json:"slug"`
			}{ID: 11, Slug: "security-check"}},
			{ID: 6, Enabled: false, App: struct {
				ID   int64  `json:"id"`
				Slug string `json:"slug"`
			}{ID: 12, Slug: "disabled-check"}},
		},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Config.Actions.Environments) != 1 {
		t.Fatalf("environments = %#v, want production", result.Config.Actions.Environments)
	}
	rules := result.Config.Actions.Environments[0].CustomProtectionRules
	if rules == nil || strings.Join(*rules, ",") != "release-approval,security-check" {
		t.Fatalf("custom protection rules = %v, want sorted enabled app slugs", rules)
	}
}

func TestImportSkipsNonPublicInteractionSettings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		info githubapi.RepositoryInfo
	}{
		{"private", githubapi.RepositoryInfo{Visibility: "private", Private: true}},
		{"internal", githubapi.RepositoryInfo{Visibility: "internal"}},
		{"private flag only", githubapi.RepositoryInfo{Private: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reader := newFakeReader()
			reader.repository = tc.info
			reader.creationCap.Enabled = true
			result, err := Import(t.Context(), reader, testRepo())
			if err != nil {
				t.Fatal(err)
			}
			if reader.interactionReads != 0 {
				t.Fatalf("interaction API calls = %d, want zero", reader.interactionReads)
			}
			settings := result.Config.Settings
			if settings == nil || settings.Pages == nil || settings.InteractionLimit != nil || settings.PullRequestCreationCap != nil {
				t.Fatalf("want Pages and no interaction settings, got %#v", settings)
			}
			for format, marshal := range map[string]func(any) ([]byte, error){"yaml": yaml.Marshal, "json": json.Marshal} {
				data, err := marshal(result.Config)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(data), "interactionLimit") || strings.Contains(string(data), "pullRequestCreationCap") {
					t.Errorf("%s contains unsupported interaction settings", format)
				}
			}
		})
	}
}

func TestImportPublicInteractionSettingsDisabled(t *testing.T) {
	t.Parallel()
	result, err := Import(t.Context(), newFakeReader(), testRepo())
	if err != nil {
		t.Fatal(err)
	}
	settings := result.Config.Settings
	if settings.InteractionLimit == nil || settings.InteractionLimit.Enabled || settings.PullRequestCreationCap == nil || settings.PullRequestCreationCap.Enabled {
		t.Fatalf("want both interaction settings explicitly disabled, got %#v", settings)
	}
}

func TestImportPublicInteractionErrors(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"limit", "cap", "bypass"} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()
			reader := newFakeReader()
			failure := &githubapi.APIError{StatusCode: 405, Method: "GET"}
			switch field {
			case "limit":
				reader.interactionLimitErr = failure
			case "cap":
				reader.creationCapErr = failure
			case "bypass":
				reader.creationCap.Enabled = true
				reader.creationCapBypassErr = failure
			}
			if _, err := Import(t.Context(), reader, testRepo()); !errors.Is(err, failure) {
				t.Fatalf("Import() error = %v, want wrapped HTTP 405", err)
			}
		})
	}
}

func TestImportMapsRepositoryInteractionSettings(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.interactionLimit = githubapi.RepositoryInteractionLimit{
		Limit: "contributors_only", Origin: "repository", ExpiresAt: time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339),
	}
	reader.creationCap = githubapi.PullRequestCreationCap{Enabled: true, MaxOpenPullRequests: 5, IncludeDrafts: true}
	reader.creationCapBypasses = []githubapi.InteractionBypassUser{{Login: "zeta"}, {Login: "alpha"}}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	settings := result.Config.Settings
	if settings.InteractionLimit == nil || !settings.InteractionLimit.Enabled || settings.InteractionLimit.Limit != "contributors_only" || settings.InteractionLimit.Expiry != "three_days" {
		t.Fatalf("interaction limit = %#v, want enabled contributors_only with three_days preset", settings.InteractionLimit)
	}
	if settings.PullRequestCreationCap == nil || !settings.PullRequestCreationCap.Enabled || settings.PullRequestCreationCap.MaxOpenPullRequests != 5 || !settings.PullRequestCreationCap.IncludeDrafts {
		t.Fatalf("pull request creation cap = %#v", settings.PullRequestCreationCap)
	}
	if users := settings.PullRequestCreationCap.BypassUsers; users == nil || strings.Join(*users, ",") != "alpha,zeta" {
		t.Fatalf("pull request cap bypass users = %v, want sorted list", users)
	}
	if !hasDiagnostic(result.Diagnostics, "settings.interactionLimit.expiresAt") {
		t.Fatalf("diagnostics = %#v, want explicit absolute expiry limitation", result.Diagnostics)
	}
}

func testRepo() githubapi.Repository { return githubapi.Repository{Owner: "octo", Name: "demo"} }

func TestImportMapsRepositorySettings(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.repository = githubapi.RepositoryInfo{
		Description: "existing description", Homepage: "https://example.com",
		Visibility: "public", DefaultBranch: "main", Archived: false,
		Topics: []string{"b", "a"}, HasIssues: true, HasWiki: false,
		AllowMergeCommit: true, MergeCommitTitle: "PR_TITLE",
		AllowForking: true, HasPullRequests: true, HasDownloads: false,
		PullRequestCreationPolicy: "all", AllowUpdateBranch: false,
		WebCommitSignoffRequired: false,
	}
	reader.immutableReleases = githubapi.ImmutableReleases{Enabled: true}
	reader.workflowAccess = githubapi.WorkflowRepositoryAccess{AccessLevel: "organization"}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	repo := result.Config.Repository
	if repo.Description == nil || *repo.Description != "existing description" {
		t.Fatalf("Description = %v, want a pointer to %q", repo.Description, "existing description")
	}
	if repo.Homepage == nil || *repo.Homepage != "https://example.com" {
		t.Fatalf("Homepage = %v", repo.Homepage)
	}
	if repo.Archived == nil || *repo.Archived {
		t.Fatalf("Archived = %v, want a pointer to false", repo.Archived)
	}
	if len(repo.Topics) != 2 {
		t.Fatalf("Topics = %v, want the two declared topics preserved", repo.Topics)
	}
	if repo.Features == nil || repo.Features.Issues == nil || !*repo.Features.Issues {
		t.Fatalf("Features.Issues = %v, want true", repo.Features)
	}
	if repo.Features.Wiki == nil || *repo.Features.Wiki {
		t.Fatalf("Features.Wiki = %v, want false", repo.Features.Wiki)
	}
	if repo.ReleaseImmutability == nil || !*repo.ReleaseImmutability {
		t.Fatalf("ReleaseImmutability = %v, want true", repo.ReleaseImmutability)
	}
	if repo.MergeCommitTitle != "PR_TITLE" {
		t.Fatalf("MergeCommitTitle = %q", repo.MergeCommitTitle)
	}
	if result.Config.Actions == nil || result.Config.Actions.WorkflowAccessLevel != "" {
		t.Fatalf("Actions.WorkflowAccessLevel = %#v, want unset for a public repository", result.Config.Actions)
	}
	if !hasDiagnostic(result.Diagnostics, "actions.workflowAccessLevel") {
		t.Fatalf("Diagnostics = %#v, want one for actions.workflowAccessLevel", result.Diagnostics)
	}
	if repo.AllowForking == nil || !*repo.AllowForking || repo.HasPullRequests == nil || !*repo.HasPullRequests || repo.HasDownloads == nil || *repo.HasDownloads {
		t.Fatalf("general repository settings were not imported: %#v", repo)
	}
	if repo.PullRequestCreationPolicy != "all" || repo.AllowUpdateBranch == nil || *repo.AllowUpdateBranch || repo.WebCommitSignoffRequired == nil || *repo.WebCommitSignoffRequired {
		t.Fatalf("pull request and signoff settings were not imported: %#v", repo)
	}
	// Local intent must never be inferred from repository state.
	if repo.Create {
		t.Fatal("Create was set from repository state; it is local intent")
	}
	if repo.AllowVisibilityChange {
		t.Fatal("AllowVisibilityChange was set from repository state; it is local intent")
	}
}

func TestImportMapsCopilotCodeReviewSettingsAndPreservesFalse(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reviewEffort := "max"
	customInstructions := false
	mcp := true
	severity := "low_and_medium"
	crossRepo := false
	reader.copilotCodeReview = githubapi.CopilotCodeReviewSettings{
		ReviewEffort:              githubapi.CopilotReviewEffort{Configured: &reviewEffort, Effective: "max"},
		AvailableReviewEfforts:    []string{"lite", "balanced", "max"},
		CustomInstructionsEnabled: &customInstructions, MCPEnabled: &mcp, SeverityFilter: &severity, CrossRepoContextEnabled: &crossRepo,
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	settings := result.Config.Settings.CopilotCodeReview
	if settings == nil || settings.ReviewEffort == nil || *settings.ReviewEffort != "max" || settings.CustomInstructionsEnabled == nil || *settings.CustomInstructionsEnabled || settings.MCPEnabled == nil || !*settings.MCPEnabled || settings.SeverityFilter == nil || *settings.SeverityFilter != severity || settings.CrossRepoContextEnabled == nil || *settings.CrossRepoContextEnabled {
		t.Fatalf("CopilotCodeReview = %#v, want configured value and explicit false preserved", settings)
	}
}

func TestImportReportsAmbiguousCopilotReviewEffortAndDoesNotImportEffectiveValue(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	customInstructions := true
	mcp := false
	severity := "no_filter"
	reader.copilotCodeReview = githubapi.CopilotCodeReviewSettings{
		ReviewEffort:              githubapi.CopilotReviewEffort{Effective: "balanced"},
		AvailableReviewEfforts:    []string{"lite", "balanced", "max"},
		CustomInstructionsEnabled: &customInstructions, MCPEnabled: &mcp, SeverityFilter: &severity,
	}
	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	settings := result.Config.Settings.CopilotCodeReview
	if settings == nil || settings.ReviewEffort != nil || settings.MCPEnabled == nil || *settings.MCPEnabled {
		t.Fatalf("CopilotCodeReview = %#v, want null effort omitted and false retained", settings)
	}
	if !hasDiagnostic(result.Diagnostics, "settings.copilotCodeReview.reviewEffort") {
		t.Fatalf("Diagnostics = %#v, want ambiguous effort diagnostic", result.Diagnostics)
	}
}

func TestImportReportsCopilotSettings403And404ButReturnsOtherFailures(t *testing.T) {
	t.Parallel()
	for _, status := range []int{403, 404} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			t.Parallel()
			reader := newFakeReader()
			reader.copilotCodeReviewErr = &githubapi.APIError{StatusCode: status, Method: "GET"}
			result, err := Import(context.Background(), reader, testRepo())
			if err != nil {
				t.Fatalf("Import() error = %v", err)
			}
			if result.Config.Settings.CopilotCodeReview != nil || !hasDiagnostic(result.Diagnostics, "settings.copilotCodeReview") {
				t.Fatalf("CopilotCodeReview = %#v, diagnostics = %#v", result.Config.Settings.CopilotCodeReview, result.Diagnostics)
			}
		})
	}
	reader := newFakeReader()
	reader.copilotCodeReviewErr = &githubapi.APIError{StatusCode: 403, Method: "GET", Message: "API rate limit exceeded"}
	if _, err := Import(context.Background(), reader, testRepo()); err == nil {
		t.Fatal("Import() succeeded after a rate-limited Copilot settings read")
	}
	reader.copilotCodeReviewErr = errors.New("transport unavailable")
	if _, err := Import(context.Background(), reader, testRepo()); err == nil {
		t.Fatal("Import() succeeded after a transport failure")
	}
}

func TestImportMapsAdditionalRepositorySettings(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.repository.Owner.Type = "Organization"
	reader.pages = githubapi.PagesSite{
		BuildType: "workflow", Source: &githubapi.PagesSource{Branch: "main", Path: "/"}, CNAME: "docs.example.test", HTTPSEnforced: true,
	}
	reader.getPagesErr = nil
	reader.webhooks = []githubapi.RepositoryWebhook{{
		ID: 44, Name: "web", Active: true, Events: []string{"push", "pull_request"},
		Config: githubapi.WebhookConfig{URL: "https://hooks.example.test/events", ContentType: "json", InsecureSSL: "0"},
	}}
	reader.autolinks = []githubapi.Autolink{{ID: 3, KeyPrefix: "ISSUE-", URLTemplate: "https://issues.example.test/<num>", IsAlphanumeric: true}}
	reader.deployKeys = []githubapi.DeployKey{{ID: 8, Title: "read-only", Key: "ssh-ed25519 AAAA test", ReadOnly: true}}
	reader.collaborators = []githubapi.Collaborator{{Login: "octo", Permission: "admin"}, {Login: "writer", Permission: "push"}}
	reader.teams = []githubapi.RepositoryTeam{{Slug: "maintainers", Permission: "maintain"}}
	reader.customProperties = []githubapi.CustomPropertyValue{{PropertyName: "tier", Value: "gold"}}
	immutableSubject := true
	reader.oidcCustomization = githubapi.OIDCSubjectCustomization{UseDefault: false, IncludeClaimKeys: []string{"repo", "context"}, UseImmutableSubject: &immutableSubject}
	reader.protectedBranches = []githubapi.Branch{{Name: "main", Protected: true}}
	reader.branchProtections["main"] = map[string]any{
		"url": "https://api.example.test/protection", "enforce_admins": map[string]any{"url": "https://api.example.test/enforce", "enabled": true},
		"allow_force_pushes":     map[string]any{"enabled": false},
		"required_status_checks": map[string]any{"url": "https://api.example.test/checks", "contexts_url": "https://api.example.test/contexts", "strict": true, "contexts": []any{"ci"}},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	settings := result.Config.Settings
	if result.Config.Actions == nil || result.Config.Actions.OIDCSubjectCustomization == nil || result.Config.Actions.OIDCSubjectCustomization.UseDefault || len(result.Config.Actions.OIDCSubjectCustomization.IncludeClaimKeys) != 2 || result.Config.Actions.OIDCSubjectCustomization.UseImmutableSubject == nil || !*result.Config.Actions.OIDCSubjectCustomization.UseImmutableSubject {
		t.Fatalf("Actions OIDC customization = %#v", result.Config.Actions)
	}
	if settings == nil || settings.Pages == nil || !settings.Pages.Enabled || settings.Pages.Source == nil || settings.Pages.Source.Branch != "main" || settings.Pages.HTTPSRequired == nil || !*settings.Pages.HTTPSRequired {
		t.Fatalf("Pages settings = %#v", settings)
	}
	if len(settings.Webhooks) != 1 || settings.Webhooks[0].URL != "https://hooks.example.test/events" || settings.Webhooks[0].Events[0] != "push" {
		t.Fatalf("Webhooks = %#v", settings.Webhooks)
	}
	if len(settings.Autolinks) != 1 || settings.Autolinks[0].KeyPrefix != "ISSUE-" || !settings.Autolinks[0].IsAlphanumeric {
		t.Fatalf("Autolinks = %#v", settings.Autolinks)
	}
	if len(settings.DeployKeys) != 1 || !settings.DeployKeys[0].ReadOnly {
		t.Fatalf("DeployKeys = %#v", settings.DeployKeys)
	}
	if len(settings.Collaborators) != 1 || settings.Collaborators[0].Login != "writer" {
		t.Fatalf("Collaborators = %#v; repository owner should not be repeated", settings.Collaborators)
	}
	if len(settings.Teams) != 1 || settings.Teams[0].Slug != "maintainers" || len(settings.CustomProperties) != 1 {
		t.Fatalf("team/custom property settings = %#v / %#v", settings.Teams, settings.CustomProperties)
	}
	if len(settings.BranchProtections) != 1 || settings.BranchProtections[0].Branch != "main" {
		t.Fatalf("BranchProtections = %#v", settings.BranchProtections)
	}
	protection := settings.BranchProtections[0].Settings
	if protection["url"] != nil || protection["enforce_admins"] != true || protection["allow_force_pushes"] != false {
		t.Fatalf("branch protection request normalization = %#v", protection)
	}
	webhookSecretDiagnostic := false
	for _, diagnostic := range result.Diagnostics {
		if strings.Contains(diagnostic.Resource, "webhooks") && strings.Contains(diagnostic.Resource, ".secret") {
			webhookSecretDiagnostic = true
			break
		}
	}
	if !webhookSecretDiagnostic {
		t.Fatalf("webhook secret omission was not diagnosed: %#v", result.Diagnostics)
	}
}

func TestImportDeclaresEmptyTopicsExplicitly(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if result.Config.Repository.Topics == nil {
		t.Fatal("Topics was nil, want a non-nil empty slice so an empty topic set is actively declared, not left unmanaged")
	}
	if len(result.Config.Repository.Topics) != 0 {
		t.Fatalf("Topics = %v, want empty", result.Config.Repository.Topics)
	}
}

func TestImportMapsLabelsAndMilestonesSortedWithDateOnlyDueOn(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.labels = []githubapi.Label{
		{Name: "zeta", Color: "ffffff"},
		{Name: "alpha", Color: "d73a4a", Description: "first"},
	}
	reader.milestones = []githubapi.Milestone{
		{Title: "v2", State: "open"},
		{Title: "v1", State: "closed", DueOn: "2026-12-01T00:00:00Z"},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Config.Labels) != 2 || result.Config.Labels[0].Name != "alpha" || result.Config.Labels[1].Name != "zeta" {
		t.Fatalf("Labels = %#v, want alpha then zeta", result.Config.Labels)
	}
	if len(result.Config.Milestones) != 2 || result.Config.Milestones[0].Title != "v1" {
		t.Fatalf("Milestones = %#v, want sorted by title", result.Config.Milestones)
	}
	if result.Config.Milestones[0].DueOn != "2026-12-01" {
		t.Fatalf("DueOn = %q, want the date part only", result.Config.Milestones[0].DueOn)
	}
}

func TestImportMapsRulesetDetailNotJustTheListSummary(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.rulesets = []githubapi.Ruleset{{ID: 7, Name: "protect-main", Target: "branch", Enforcement: "active"}}
	reader.rulesetDetail[7] = githubapi.Ruleset{
		ID: 7, Name: "protect-main", Target: "branch", Enforcement: "active",
		Conditions: map[string]any{"ref_name": map[string]any{"include": []any{"~DEFAULT_BRANCH"}, "exclude": []any{}}},
		Rules:      []map[string]any{{"type": "deletion"}},
		BypassActors: []githubapi.BypassActor{
			{ActorID: 5, ActorType: "RepositoryRole", BypassMode: "always"},
		},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Config.Rulesets) != 1 {
		t.Fatalf("Rulesets = %#v, want one ruleset", result.Config.Rulesets)
	}
	ruleset := result.Config.Rulesets[0]
	if ruleset.Name != "protect-main" || len(ruleset.Include) != 1 || ruleset.Include[0] != "~DEFAULT_BRANCH" {
		t.Fatalf("ruleset = %#v", ruleset)
	}
	if len(ruleset.Rules) != 1 || ruleset.Rules[0].Type != "deletion" {
		t.Fatalf("Rules = %#v, want the deletion rule the list summary omits", ruleset.Rules)
	}
	if len(ruleset.BypassActors) != 1 || ruleset.BypassActors[0].Role != "admin" {
		t.Fatalf("BypassActors = %#v, want role admin for actor ID 5", ruleset.BypassActors)
	}
}

// TestImportNormalizesRuleParametersForByteStableOutput guards against the
// two ways decoded JSON rule parameters could make import output vary
// between runs of the same live state: a whole number decoding as float64
// (which must read back as an integer, not 5 vs 5.0), and Go's randomized
// map iteration order (which encoding/json and yaml.v3 already resolve by
// always encoding a map's keys sorted — this test locks that combination in
// rather than trusting it silently).
func TestImportNormalizesRuleParametersForByteStableOutput(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.rulesets = []githubapi.Ruleset{{ID: 1, Name: "r", Target: "branch", Enforcement: "active"}}
	reader.rulesetDetail[1] = githubapi.Ruleset{
		Name: "r", Target: "branch", Enforcement: "active",
		Conditions: map[string]any{"ref_name": map[string]any{"include": []any{"~ALL"}}},
		Rules: []map[string]any{{
			"type": "required_status_checks",
			"parameters": map[string]any{
				"zebra_max_count": float64(5),   // whole number: must import as an int, not 5.0
				"apple_ratio":     float64(1.5), // genuine fraction: must be preserved exactly
				"mango_nested":    map[string]any{"count": float64(3)},
			},
		}},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	params := result.Config.Rulesets[0].Rules[0].Parameters
	if v, ok := params["zebra_max_count"].(int64); !ok || v != 5 {
		t.Fatalf("zebra_max_count = %#v, want int64(5)", params["zebra_max_count"])
	}
	if v, ok := params["apple_ratio"].(float64); !ok || v != 1.5 {
		t.Fatalf("apple_ratio = %#v, want float64(1.5) preserved", params["apple_ratio"])
	}
	nested, ok := params["mango_nested"].(map[string]any)
	if !ok {
		t.Fatalf("mango_nested = %#v, want a nested map", params["mango_nested"])
	}
	if v, ok := nested["count"].(int64); !ok || v != 3 {
		t.Fatalf("mango_nested.count = %#v, want int64(3), normalization must recurse", nested["count"])
	}

	// Marshal twice and confirm byte-identical output despite Go's
	// randomized map iteration order — this is the actual guarantee a
	// repeated import needs, not just the typed assertions above.
	first, err := yaml.Marshal(result.Config)
	if err != nil {
		t.Fatal(err)
	}
	second, err := yaml.Marshal(result.Config)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("two marshals of the same import result differ:\n--- first ---\n%s\n--- second ---\n%s", first, second)
	}
	if strings.Contains(string(first), "5.0") {
		t.Fatalf("output = %s, want the whole-number parameter rendered as 5, not 5.0", first)
	}
}

func TestImportReversesEveryBypassActorType(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	include := map[string]any{"ref_name": map[string]any{"include": []any{"~ALL"}}}
	reader.rulesets = []githubapi.Ruleset{{ID: 1, Name: "r", Target: "branch", Enforcement: "active"}}
	reader.rulesetDetail[1] = githubapi.Ruleset{
		Name: "r", Target: "branch", Enforcement: "active", Conditions: include,
		BypassActors: []githubapi.BypassActor{
			{ActorID: 2, ActorType: "RepositoryRole", BypassMode: "always"},   // maintain
			{ActorID: 4, ActorType: "RepositoryRole", BypassMode: "always"},   // write
			{ActorID: 5, ActorType: "RepositoryRole", BypassMode: "always"},   // admin
			{ActorID: 900, ActorType: "RepositoryRole", BypassMode: "always"}, // custom role
			{ActorID: 1, ActorType: "OrganizationAdmin", BypassMode: "always"},
			{ActorID: 42, ActorType: "Team", BypassMode: "always"},
			{ActorID: 7, ActorType: "Integration", BypassMode: "pull_request"},
			{ActorID: 1450745, ActorType: "User", BypassMode: "always"},
		},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	actors := result.Config.Rulesets[0].BypassActors
	if len(actors) != 8 {
		t.Fatalf("len(actors) = %d, want 8", len(actors))
	}
	want := []config.BypassActorConfig{
		{Role: "maintain", BypassMode: "always"},
		{Role: "write", BypassMode: "always"},
		{Role: "admin", BypassMode: "always"},
		{CustomRole: "id:900", BypassMode: "always"},
		{OrgAdmin: true, BypassMode: "always"},
		{Team: "id:42", BypassMode: "always"},
		{App: "id:7", BypassMode: "pull_request"},
		{User: "id:1450745", BypassMode: "always"},
	}
	for i, w := range want {
		if actors[i] != w {
			t.Fatalf("actors[%d] = %#v, want %#v", i, actors[i], w)
		}
	}
}

func TestImportReportsInheritedRulesetAsDiagnosticAndSkipsIt(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.rulesets = []githubapi.Ruleset{
		{ID: 1, Name: "org-wide", Target: "branch", Enforcement: "active", SourceType: "Organization"},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Config.Rulesets) != 0 {
		t.Fatalf("Rulesets = %#v, want the inherited ruleset omitted", result.Config.Rulesets)
	}
	if !hasDiagnostic(result.Diagnostics, "ruleset.org-wide") {
		t.Fatalf("Diagnostics = %#v, want one for ruleset.org-wide", result.Diagnostics)
	}
}

func TestImportReportsUnrepresentableRulesetWithoutRefNameInclude(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.rulesets = []githubapi.Ruleset{{ID: 1, Name: "push-rule", Target: "push", Enforcement: "active"}}
	reader.rulesetDetail[1] = githubapi.Ruleset{Name: "push-rule", Target: "push", Enforcement: "active"}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Config.Rulesets) != 0 {
		t.Fatalf("Rulesets = %#v, want the unrepresentable ruleset omitted", result.Config.Rulesets)
	}
	if !hasDiagnostic(result.Diagnostics, "ruleset.push-rule") {
		t.Fatalf("Diagnostics = %#v, want one for ruleset.push-rule", result.Diagnostics)
	}
}

func TestImportActionsFetchesSelectedActionsOnlyWhenSelected(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.actionsPermissions = githubapi.ActionsPermissions{Enabled: true, AllowedActions: "all"}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if result.Config.Actions.SelectedActions != nil {
		t.Fatalf("SelectedActions = %#v, want nil when allowedActions is not \"selected\"", result.Config.Actions.SelectedActions)
	}

	reader.actionsPermissions = githubapi.ActionsPermissions{Enabled: true, AllowedActions: "selected"}
	reader.selectedActions = githubapi.SelectedActions{GitHubOwnedAllowed: true, PatternsAllowed: []string{"actions/checkout@*"}}
	result, err = Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if result.Config.Actions.SelectedActions == nil || !result.Config.Actions.SelectedActions.GitHubOwnedAllowed {
		t.Fatalf("SelectedActions = %#v, want the fetched allowlist", result.Config.Actions.SelectedActions)
	}
}

func TestImportSkipsForkApprovalForPrivateRepositoryAndReportsWhy(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.repository = githubapi.RepositoryInfo{Visibility: "private", Private: true}
	reader.getForkApprovalErr = errors.New("GitHub would reject this on a private repository")

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if result.Config.Actions.ForkPullRequestApproval != "" {
		t.Fatalf("ForkPullRequestApproval = %q, want empty for a private repository", result.Config.Actions.ForkPullRequestApproval)
	}
	if !hasDiagnostic(result.Diagnostics, "actions.forkPullRequestApproval") {
		t.Fatalf("Diagnostics = %#v, want one for actions.forkPullRequestApproval", result.Diagnostics)
	}
}

func TestImportKeepsEnvironmentBranchPolicyTypes(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.environments = []githubapi.Environment{{Name: "production", DeploymentBranchPolicy: &githubapi.DeploymentBranchPolicy{CustomBranchPolicies: true}}}
	reader.environmentPolicies = map[string][]githubapi.EnvironmentBranchPolicy{
		"production": {{ID: 1, Name: "v*", Type: "tag"}, {ID: 2, Name: "release/*", Type: "branch"}},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	environment := result.Config.Actions.Environments[0]
	if environment.BranchPolicies == nil {
		t.Fatalf("BranchPolicies = nil, want both patterns with their types")
	}
	got := make([]string, 0, len(*environment.BranchPolicies))
	for _, policy := range *environment.BranchPolicies {
		got = append(got, policy.Type+":"+policy.Name)
	}
	if strings.Join(got, ",") != "branch:release/*,tag:v*" {
		t.Fatalf("BranchPolicies = %v, want the tag pattern kept as a tag", got)
	}
	for _, diagnostic := range result.Diagnostics {
		if strings.HasPrefix(diagnostic.Resource, "actions.environment.") {
			t.Fatalf("Diagnostics = %#v, want none for the environment when every type is reported", result.Diagnostics)
		}
	}
}

func TestImportLeavesBranchPolicyWithUnknownTypeUnmanaged(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.environments = []githubapi.Environment{{Name: "production", DeploymentBranchPolicy: &githubapi.DeploymentBranchPolicy{CustomBranchPolicies: true}}}
	reader.environmentPolicies = map[string][]githubapi.EnvironmentBranchPolicy{
		"production": {{ID: 1, Name: "v*"}},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	environment := result.Config.Actions.Environments[0]
	if environment.BranchPolicies != nil || environment.DeploymentBranchPolicy != nil {
		t.Fatalf("environment = %#v, want the deployment branch policy left unmanaged rather than assumed to be a branch", environment)
	}
	if !hasDiagnostic(result.Diagnostics, "actions.environment.production.branchPolicies") {
		t.Fatalf("Diagnostics = %#v, want one for the unknown pattern type", result.Diagnostics)
	}
	if err := config.Validate(&result.Config); err != nil {
		t.Fatalf("imported configuration is invalid: %v", err)
	}
}

func TestImportReadsWorkflowAccessLevelOnlyForPrivateOrInternalRepository(t *testing.T) {
	t.Parallel()
	for _, info := range []githubapi.RepositoryInfo{
		{Visibility: "private", Private: true},
		{Visibility: "internal", Private: true},
	} {
		reader := newFakeReader()
		reader.repository = info
		reader.getForkApprovalErr = errors.New("not read for a private repository")
		reader.workflowAccess = githubapi.WorkflowRepositoryAccess{AccessLevel: "organization"}

		result, err := Import(context.Background(), reader, testRepo())
		if err != nil {
			t.Fatalf("%s: Import() error = %v", info.Visibility, err)
		}
		if result.Config.Actions.WorkflowAccessLevel != "organization" {
			t.Fatalf("%s: WorkflowAccessLevel = %q, want organization", info.Visibility, result.Config.Actions.WorkflowAccessLevel)
		}
		if hasDiagnostic(result.Diagnostics, "actions.workflowAccessLevel") {
			t.Fatalf("%s: Diagnostics = %#v, want none for actions.workflowAccessLevel", info.Visibility, result.Diagnostics)
		}
	}
}

func TestImportReportsActionsAndAgentSecretNamesAsDiagnosticsWithoutValues(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.actionSecrets = githubapi.SecretList{Secrets: []githubapi.SecretMetadata{{Name: "RELEASE_TOKEN"}}}
	reader.agentSecrets = githubapi.SecretList{Secrets: []githubapi.SecretMetadata{{Name: "AGENT_TOKEN"}}}
	reader.agentVariables = githubapi.AgentVariableList{Variables: []githubapi.AgentVariable{{Name: "REGION", Value: "us-east-1"}}}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if !hasDiagnostic(result.Diagnostics, "actions.secret.RELEASE_TOKEN") {
		t.Fatalf("Diagnostics = %#v, want actions.secret.RELEASE_TOKEN", result.Diagnostics)
	}
	if !hasDiagnostic(result.Diagnostics, "agents.secret.AGENT_TOKEN") {
		t.Fatalf("Diagnostics = %#v, want agents.secret.AGENT_TOKEN", result.Diagnostics)
	}
	// Confirm no secret value ever reaches the configuration itself.
	marshaled, _ := yaml.Marshal(result.Config)
	if strings.Contains(string(marshaled), "RELEASE_TOKEN") || strings.Contains(string(marshaled), "AGENT_TOKEN") {
		t.Fatalf("secret names leaked into the marshaled configuration:\n%s", marshaled)
	}
}

func TestImportOmitsAgentsSectionWhenThereAreNoAgentVariables(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if result.Config.Agents != nil {
		t.Fatalf("Agents = %#v, want nil when there are no agent variables", result.Config.Agents)
	}
}

func TestImportAutomationTagsAndMemberships(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.agentAutomationTags = githubapi.AgentAutomationTagList{Tags: []githubapi.AgentAutomationTag{{ID: "tag-1", Name: "Release", Description: "Release automations"}}}
	reader.agentAutomations.Automations = []githubapi.AgentAutomation{{ID: "auto-1", TagIDs: []string{"tag-1"}, UnavailableTagIDs: []string{}, TagMembershipVersion: "v1"}}
	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if result.Config.Agents == nil || len(result.Config.Agents.AutomationTags) != 1 {
		t.Fatalf("Agents=%#v", result.Config.Agents)
	}
	tag := result.Config.Agents.AutomationTags[0]
	if tag.ID != "tag-1" || tag.Name != "Release" || len(tag.AutomationIDs) != 1 || tag.AutomationIDs[0] != "auto-1" {
		t.Fatalf("tag=%#v", tag)
	}
}

func TestImportAgentAutomationReadCancellationIsAnError(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		configure func(*fakeReader)
	}{
		{
			name: "tag catalog",
			configure: func(reader *fakeReader) {
				reader.agentAutomationTagsErr = errors.New("tag read interrupted")
			},
		},
		{
			name: "membership",
			configure: func(reader *fakeReader) {
				reader.agentAutomationTags = githubapi.AgentAutomationTagList{Tags: []githubapi.AgentAutomationTag{{ID: "tag-1", Name: "Release"}}}
				reader.agentAutomationsErr = errors.New("membership read interrupted")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reader := newFakeReader()
			tc.configure(reader)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, _, err := importAgents(ctx, reader, testRepo())
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("importAgents() error = %v, want context.Canceled", err)
			}
		})
	}
}

func TestImportSecurityFeatures(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.vulnAlertsEnabled = true
	reader.securityFixes = false
	reader.privateVR = true
	reader.codeQL = githubapi.CodeQLDefaultSetupStatus{State: "configured"}
	reader.aiScan = githubapi.AIScanSetting{PRScan: "enabled"}
	reader.repository = githubapi.RepositoryInfo{
		Visibility: "public",
		SecurityAndAnalysis: &githubapi.SecurityAndAnalysisStatus{
			SecretScanning:            &githubapi.SecurityFeature{Status: "enabled"},
			SecretScanningPushProtect: &githubapi.SecurityFeature{Status: "disabled"},
		},
	}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	security := result.Config.Security
	if security.DependabotAlerts == nil || !security.DependabotAlerts.Enabled {
		t.Fatalf("DependabotAlerts = %#v", security.DependabotAlerts)
	}
	if security.DependabotSecurityUpdates == nil || security.DependabotSecurityUpdates.Enabled {
		t.Fatalf("DependabotSecurityUpdates = %#v", security.DependabotSecurityUpdates)
	}
	if security.SecretScanning == nil || !security.SecretScanning.Enabled {
		t.Fatalf("SecretScanning = %#v", security.SecretScanning)
	}
	if security.PushProtection == nil || security.PushProtection.Enabled {
		t.Fatalf("PushProtection = %#v", security.PushProtection)
	}
	if security.CodeQLDefaultSetup == nil || !security.CodeQLDefaultSetup.Enabled {
		t.Fatalf("CodeQLDefaultSetup = %#v", security.CodeQLDefaultSetup)
	}
	if security.PrivateVulnerabilityReporting == nil || !security.PrivateVulnerabilityReporting.Enabled {
		t.Fatalf("PrivateVulnerabilityReporting = %#v", security.PrivateVulnerabilityReporting)
	}
	if security.AIPullRequestScan == nil || !security.AIPullRequestScan.Enabled {
		t.Fatalf("AIPullRequestScan = %#v", security.AIPullRequestScan)
	}
	if !hasDiagnostic(result.Diagnostics, "security.dependencyGraph") {
		t.Fatalf("Diagnostics = %#v, want security.dependencyGraph (no read endpoint exists)", result.Diagnostics)
	}
	if hasDiagnostic(result.Diagnostics, "security.aiPullRequestScan") {
		t.Fatalf("Diagnostics = %#v, want no security.aiPullRequestScan diagnostic when its state was read", result.Diagnostics)
	}
}

func TestImportMapsAIPullRequestScanStatus(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		prScan string
		want   bool
	}{
		{prScan: "enabled", want: true},
		{prScan: "disabled", want: false},
	} {
		t.Run(tc.prScan, func(t *testing.T) {
			t.Parallel()
			reader := newFakeReader()
			reader.aiScan = githubapi.AIScanSetting{PRScan: tc.prScan}

			result, err := Import(context.Background(), reader, testRepo())
			if err != nil {
				t.Fatal(err)
			}
			got := result.Config.Security.AIPullRequestScan
			if got == nil || got.Enabled != tc.want || got.Optional {
				t.Fatalf("AIPullRequestScan = %#v, want enabled=%t with optional left unset (local intent)", got, tc.want)
			}
			if hasDiagnostic(result.Diagnostics, "security.aiPullRequestScan") {
				t.Fatalf("Diagnostics = %#v, want none for security.aiPullRequestScan", result.Diagnostics)
			}
		})
	}
}

// TestImportReportsUnreadableAIPullRequestScanInsteadOfWritingFalse guards
// the design rule that a feature whose state cannot be read is reported,
// not written as disabled: GitHub answers 403 when Advanced Security is not
// enabled, and an imported enabled: false would never converge.
func TestImportReportsUnreadableAIPullRequestScanInsteadOfWritingFalse(t *testing.T) {
	t.Parallel()
	for _, status := range []int{403, 404} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			t.Parallel()
			reader := newFakeReader()
			reader.getAIScanErr = &githubapi.APIError{StatusCode: status}

			result, err := Import(context.Background(), reader, testRepo())
			if err != nil {
				t.Fatalf("Import() error = %v, want HTTP %d reported as a diagnostic", err, status)
			}
			if result.Config.Security.AIPullRequestScan != nil {
				t.Fatalf("AIPullRequestScan = %#v, want nil when GitHub answered HTTP %d", result.Config.Security.AIPullRequestScan, status)
			}
			if !hasDiagnostic(result.Diagnostics, "security.aiPullRequestScan") {
				t.Fatalf("Diagnostics = %#v, want one for security.aiPullRequestScan", result.Diagnostics)
			}
		})
	}
}

func TestImportAIPullRequestScanServerErrorIsAnError(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.getAIScanErr = &githubapi.APIError{StatusCode: 500}

	_, err := Import(context.Background(), reader, testRepo())
	if err == nil {
		t.Fatal("Import() unexpectedly succeeded despite an HTTP 500 from the AI Scan read")
	}
	if !strings.Contains(err.Error(), "AI Scan for pull requests") {
		t.Fatalf("Import() error = %v, want it to name the AI Scan read", err)
	}
}

func TestImportTreatsCodeQL404AsNotConfigured(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.getCodeQLErr = &githubapi.APIError{StatusCode: 404}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if result.Config.Security.CodeQLDefaultSetup == nil || result.Config.Security.CodeQLDefaultSetup.Enabled {
		t.Fatalf("CodeQLDefaultSetup = %#v, want disabled on a 404", result.Config.Security.CodeQLDefaultSetup)
	}
	if hasDiagnostic(result.Diagnostics, "security.codeqlDefaultSetup") {
		t.Fatalf("Diagnostics = %#v, want none for security.codeqlDefaultSetup on a 404", result.Diagnostics)
	}
}

// TestImportReportsCodeQL403AsDiagnostic guards docs/adr.md record 9: GitHub
// answers the CodeQL default setup read with 403 when code scanning is not
// enabled for the repository (a private repository without Advanced
// Security), which must not fail the import or be written as disabled.
func TestImportReportsCodeQL403AsDiagnostic(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.getCodeQLErr = &githubapi.APIError{StatusCode: 403, Message: "Code scanning is not enabled for this repository. Please enable code scanning in the repository settings."}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatalf("Import() error = %v, want HTTP 403 reported as a diagnostic", err)
	}
	if result.Config.Security.CodeQLDefaultSetup != nil {
		t.Fatalf("CodeQLDefaultSetup = %#v, want nil when GitHub answered HTTP 403", result.Config.Security.CodeQLDefaultSetup)
	}
	if !hasDiagnostic(result.Diagnostics, "security.codeqlDefaultSetup") {
		t.Fatalf("Diagnostics = %#v, want one for security.codeqlDefaultSetup", result.Diagnostics)
	}
}

// TestImportRateLimitedCodeScanningReadIsAnError guards docs/adr.md record 10:
// a 403 that GitHub marks as a rate limit says nothing about whether code
// scanning or AI Scan is available, so it fails the import like any other
// failed read instead of silently dropping the key behind a diagnostic.
func TestImportRateLimitedCodeScanningReadIsAnError(t *testing.T) {
	t.Parallel()
	rateLimited := &githubapi.APIError{StatusCode: 403, Message: "You have exceeded a secondary rate limit.", RetryAfter: time.Minute}
	for _, tc := range []struct {
		name   string
		setErr func(*fakeReader)
		want   string
	}{
		{name: "codeql", setErr: func(reader *fakeReader) { reader.getCodeQLErr = rateLimited }, want: "CodeQL default setup"},
		{name: "ai scan", setErr: func(reader *fakeReader) { reader.getAIScanErr = rateLimited }, want: "AI Scan for pull requests"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reader := newFakeReader()
			tc.setErr(reader)
			_, err := Import(context.Background(), reader, testRepo())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Import() error = %v, want the rate-limited %s read reported as an error", err, tc.want)
			}
		})
	}
}

func TestImportCodeQLServerErrorIsAnError(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.getCodeQLErr = &githubapi.APIError{StatusCode: 500}

	_, err := Import(context.Background(), reader, testRepo())
	if err == nil {
		t.Fatal("Import() unexpectedly succeeded despite an HTTP 500 from the CodeQL default setup read")
	}
	if !strings.Contains(err.Error(), "CodeQL default setup") {
		t.Fatalf("Import() error = %v, want it to name the CodeQL default setup read", err)
	}
}

func TestImportReportsSecurityFieldsAbsentFromSecurityAndAnalysis(t *testing.T) {
	t.Parallel()
	reader := newFakeReader() // SecurityAndAnalysis left nil
	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}
	if result.Config.Security.SecretScanning != nil {
		t.Fatalf("SecretScanning = %#v, want nil when GitHub reported no security_and_analysis block", result.Config.Security.SecretScanning)
	}
	if !hasDiagnostic(result.Diagnostics, "security.secretScanning") || !hasDiagnostic(result.Diagnostics, "security.pushProtection") {
		t.Fatalf("Diagnostics = %#v, want secretScanning and pushProtection reported", result.Diagnostics)
	}
}

// TestImportPropagatesAPIFailureAsError guards the distinction the design
// draws between structurally unavailable state (a diagnostic) and an actual
// authorization or communication failure (an error): the latter must never
// be silently downgraded into a diagnostic that lets Import return a
// misleadingly complete result.
func TestImportPropagatesAPIFailureAsError(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.getRepositoryErr = &githubapi.APIError{StatusCode: 403}

	_, err := Import(context.Background(), reader, testRepo())
	if err == nil {
		t.Fatal("Import() unexpectedly succeeded despite a GetRepository failure")
	}
}

func TestImportRulesetDetailFetchFailureIsAnError(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.rulesets = []githubapi.Ruleset{{ID: 1, Name: "r", Target: "branch", Enforcement: "active"}}
	reader.getRulesetErr = errors.New("network error")

	_, err := Import(context.Background(), reader, testRepo())
	if err == nil {
		t.Fatal("Import() unexpectedly succeeded despite a GetRuleset failure")
	}
}

// TestImportOutputReloadsThroughConfigLoad guards the contract that import
// output is a valid, strictly parseable schemaVersion 1 document: every
// field Import can set must exist in the schema and decode back unchanged.
func TestImportOutputReloadsThroughConfigLoad(t *testing.T) {
	t.Parallel()
	reader := newFakeReader()
	reader.repository = githubapi.RepositoryInfo{
		Description: "d", Homepage: "https://example.com", Visibility: "public",
		DefaultBranch: "main", Topics: []string{"go"},
		SecurityAndAnalysis: &githubapi.SecurityAndAnalysisStatus{
			SecretScanning:            &githubapi.SecurityFeature{Status: "enabled"},
			SecretScanningPushProtect: &githubapi.SecurityFeature{Status: "enabled"},
		},
	}
	reader.labels = []githubapi.Label{{Name: "bug", Color: "d73a4a"}}
	reader.milestones = []githubapi.Milestone{{Title: "v1", State: "open", DueOn: "2026-01-01T00:00:00Z"}}
	reader.rulesets = []githubapi.Ruleset{{ID: 3, Name: "protect", Target: "branch", Enforcement: "active"}}
	reader.rulesetDetail[3] = githubapi.Ruleset{
		Name: "protect", Target: "branch", Enforcement: "active",
		Conditions: map[string]any{"ref_name": map[string]any{"include": []any{"~DEFAULT_BRANCH"}}},
		Rules:      []map[string]any{{"type": "deletion"}},
		BypassActors: []githubapi.BypassActor{
			{ActorID: 42, ActorType: "Team", BypassMode: "always"},
		},
	}
	reader.actionVariables = githubapi.ActionVariableList{Variables: []githubapi.ActionVariable{{Name: "V", Value: "1"}}}
	reader.environments = []githubapi.Environment{{Name: "production"}}
	reader.agentVariables = githubapi.AgentVariableList{Variables: []githubapi.AgentVariable{{Name: "A", Value: "1"}}}
	reader.aiScan = githubapi.AIScanSetting{PRScan: "enabled"}

	result, err := Import(context.Background(), reader, testRepo())
	if err != nil {
		t.Fatal(err)
	}

	out, err := yaml.Marshal(result.Config)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "imported.yaml")
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(path); err != nil {
		t.Fatalf("config.Load(import output) error = %v\n--- document ---\n%s", err, out)
	}
}

func hasDiagnostic(diagnostics []Diagnostic, resource string) bool {
	for _, d := range diagnostics {
		if d.Resource == resource {
			return true
		}
	}
	return false
}

type hashReader struct {
	*fakeReader
	err error
}

func (r hashReader) GetHashAlgorithm(context.Context, githubapi.Repository) (string, error) {
	return "sha256", r.err
}

func TestImportRepositoryHashAlgorithm(t *testing.T) {
	t.Parallel()
	for _, failure := range []error{nil, os.ErrPermission} {
		result, err := Import(t.Context(), hashReader{newFakeReader(), failure}, testRepo())
		if err != nil {
			t.Fatal(err)
		}
		got := result.Config.Repository.HashAlgorithm
		if failure == nil && (got == nil || *got != "sha256") {
			t.Fatal("missing algorithm")
		}
		if failure != nil && (got != nil || !hasDiagnostic(result.Diagnostics, "repository.hashAlgorithm")) {
			t.Fatal("expected omission and diagnostic")
		}
	}
}
