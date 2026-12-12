package refresh

import (
	"encoding/json"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
)

// TestApplyJSONDoesNotMutateInputConfig guards against ApplyJSON's original
// shallow copy (`updated := *current`): config.Config nests several pointer
// fields (Actions, Security, Agents, Seed, Repository.Features), so a
// shallow struct copy still aliases them with current. Writing through
// updated.Actions.AllowedActions would silently mutate current.Actions too,
// surprising any caller that reuses current after Refresh returns.
func TestApplyJSONDoesNotMutateInputConfig(t *testing.T) {
	t.Parallel()
	current := &config.Config{
		SchemaVersion: config.CurrentSchemaVersion,
		Repository:    config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public"},
		Actions:       &config.ActionsConfig{AllowedActions: "all"},
	}
	plan := Plan{Scalars: []ScalarChange{{Path: "actions.allowedActions", Value: stringValue("selected")}}}

	data, err := ApplyJSON(current, plan)
	if err != nil {
		t.Fatal(err)
	}
	if current.Actions.AllowedActions != "all" {
		t.Fatalf("current.Actions.AllowedActions = %q, want unchanged %q", current.Actions.AllowedActions, "all")
	}
	if len(data) == 0 {
		t.Fatal("ApplyJSON returned no data")
	}
}

func TestApplyJSONSetsSecurityAIPullRequestScanKeepingOptional(t *testing.T) {
	t.Parallel()
	current := &config.Config{
		SchemaVersion: config.CurrentSchemaVersion,
		Repository:    config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public"},
		Security: &config.SecurityConfig{
			AIPullRequestScan: &config.FeatureSetting{Enabled: false, Optional: true},
		},
	}
	plan := Plan{Scalars: []ScalarChange{{Path: "security.aiPullRequestScan.enabled", Value: boolValue(true)}}}

	data, err := ApplyJSON(current, plan)
	if err != nil {
		t.Fatal(err)
	}
	var updated config.Config
	if err := json.Unmarshal(data, &updated); err != nil {
		t.Fatalf("ApplyJSON output did not decode: %v\n%s", err, data)
	}
	got := updated.Security.AIPullRequestScan
	if got == nil || !got.Enabled || !got.Optional {
		t.Fatalf("AIPullRequestScan = %#v, want enabled with optional (local intent) preserved", got)
	}
	if current.Security.AIPullRequestScan.Enabled {
		t.Fatal("ApplyJSON mutated current.Security.AIPullRequestScan")
	}
}

func TestApplyJSONUpdatesDeclaredCopilotCodeReviewFields(t *testing.T) {
	t.Parallel()
	current := &config.Config{
		SchemaVersion: config.CurrentSchemaVersion,
		Repository:    config.RepositoryConfig{Owner: "octo", Name: "demo", Visibility: "public"},
		Settings: &config.RepositorySettings{CopilotCodeReview: &config.CopilotCodeReviewConfig{
			ReviewEffort: strPtr("balanced"), MCPEnabled: boolPtr(true),
			CrossRepoContextEnabled: boolPtr(true),
		}},
	}
	data, err := ApplyJSON(current, Plan{Scalars: []ScalarChange{
		{Path: "settings.copilotCodeReview.reviewEffort", Value: stringValue("max")},
		{Path: "settings.copilotCodeReview.mcpEnabled", Value: boolValue(false)},
		{Path: "settings.copilotCodeReview.crossRepoContextEnabled", Value: boolValue(false)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var updated config.Config
	if err := json.Unmarshal(data, &updated); err != nil {
		t.Fatal(err)
	}
	settings := updated.Settings.CopilotCodeReview
	if settings.ReviewEffort == nil || *settings.ReviewEffort != "max" || settings.MCPEnabled == nil || *settings.MCPEnabled || settings.CrossRepoContextEnabled == nil || *settings.CrossRepoContextEnabled {
		t.Fatalf("CopilotCodeReview = %#v", settings)
	}
	if *current.Settings.CopilotCodeReview.MCPEnabled != true {
		t.Fatal("ApplyJSON mutated the source configuration")
	}
}
