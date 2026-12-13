package refresh

import (
	"bytes"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"gopkg.in/yaml.v3"
)

func TestRefreshRepositoryCollections(t *testing.T) {
	t.Parallel()
	src := []byte("actions:\n  policies:\n    - name: keep # untouched\n      enforcement: disabled\n      rules:\n        - type: require_lockfile\nagents:\n  automationTags:\n    - id: stable\n      name: old\n")
	var current config.Config
	if err := yaml.Unmarshal(src, &current); err != nil {
		t.Fatal(err)
	}
	live := &config.Config{Actions: &config.ActionsConfig{Policies: []config.ActionsPolicyConfig{{Name: "new-policy", Enforcement: "active", Rules: []config.RulesetRule{{Type: "require_lockfile"}}}}}, Agents: &config.AgentsConfig{AutomationTags: []config.AutomationTagConfig{{ID: "stable", Name: "renamed"}}}}
	plan := computePlan(&current, live)
	y, err := ApplyYAML(src, plan)
	if err != nil || !bytes.Contains(y, []byte("# untouched")) {
		t.Fatalf("yaml %s %v", y, err)
	}
	j, err := ApplyJSON(&current, plan)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range [][]byte{y, j} {
		var refreshed config.Config
		if err := yaml.Unmarshal(b, &refreshed); err != nil {
			t.Fatalf("decode refreshed document: %v\n%s", err, b)
		}
		if len(refreshed.Actions.Policies) != 2 || refreshed.Actions.Policies[0].Name != "keep" || refreshed.Agents.AutomationTags[0].Name != "renamed" || computePlan(&refreshed, live).Changed() {
			t.Fatalf("refresh did not converge: %s", b)
		}
	}
	if computePlan(&current, &config.Config{Actions: &config.ActionsConfig{}, Agents: &config.AgentsConfig{}}).Changed() {
		t.Fatal("unreadable collections must be retained")
	}
}
