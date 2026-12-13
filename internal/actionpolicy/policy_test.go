package actionpolicy

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
	"gopkg.in/yaml.v3"
)

func TestDecodeKeepsActorIDsAndExcludeOnlyPathReadable(t *testing.T) {
	t.Parallel()
	got, err := Decode(githubapi.ActionsPolicy{
		ID: 1, Name: "lock", SourceType: "Repository", Enforcement: "active",
		Conditions: map[string]any{"workflow_path": map[string]any{"exclude": []any{"old.yml"}}},
		Rules: []map[string]any{{"type": "restrict_actions_actors", "parameters": map[string]any{
			"allowed_actors": []any{map[string]any{"type": "User", "id": float64(41898282)}},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	asYAML, err := yaml.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(asYAML), "id: 41898282") {
		t.Fatalf("actor ID is not a plain integer:\n%s", asYAML)
	}
	asJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(asJSON), `"include"`) {
		t.Fatalf("empty include must be omitted: %s", asJSON)
	}
}

func TestMergePreservesUnspecifiedWorkflowPathConditions(t *testing.T) {
	t.Parallel()
	existing := &githubapi.ActionsPolicy{
		ID: 1, Name: "lock", SourceType: "Repository", Enforcement: "active",
		Conditions: map[string]any{"workflow_path": map[string]any{"exclude": []any{"old.yml"}}},
		Rules:      []map[string]any{{"type": "require_lockfile"}},
	}
	desired := config.ActionsPolicyConfig{
		Name: "lock", Enforcement: "disabled",
		Rules: []config.RulesetRule{{Type: "require_lockfile"}},
	}

	got, changed, err := Merge(desired, existing)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("Merge() changed = false, want enforcement update")
	}
	want := map[string]any{"workflow_path": map[string]any{"exclude": []any{"old.yml"}}}
	gotJSON, err := json.Marshal(got.Conditions)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("Merge() conditions = %s, want preserved conditions %s", gotJSON, wantJSON)
	}
}
