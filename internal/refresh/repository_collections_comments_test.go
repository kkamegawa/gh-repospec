package refresh

import (
	"strings"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"gopkg.in/yaml.v3"
)

func TestRefreshKeepsCommentsAfterRewrittenEntries(t *testing.T) {
	t.Parallel()
	src := []byte(`actions:
  policies:
    - name: first
      enforcement: disabled
      rules:
        - type: require_lockfile

    # about the second policy
    - name: second
      enforcement: disabled
      rules:
        - type: require_lockfile

# about agents
agents:
  variables: []
`)
	var current config.Config
	if err := yaml.Unmarshal(src, &current); err != nil {
		t.Fatal(err)
	}
	rules := []config.RulesetRule{{Type: "require_lockfile"}}
	live := &config.Config{Actions: &config.ActionsConfig{Policies: []config.ActionsPolicyConfig{
		{Name: "first", Enforcement: "active", Rules: rules},
		{Name: "second", Enforcement: "active", Rules: rules},
		{Name: "third", Enforcement: "active", Rules: rules},
	}}}
	out, err := ApplyYAML(src, computePlan(&current, live))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{"\n\n    # about the second policy\n    - name: second\n", "\n    - name: third\n", "\n\n# about agents\nagents:\n"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	var refreshed config.Config
	if err := yaml.Unmarshal(out, &refreshed); err != nil {
		t.Fatalf("%v\n%s", err, got)
	}
	if len(refreshed.Actions.Policies) != 3 {
		t.Fatalf("policies = %#v\n%s", refreshed.Actions.Policies, got)
	}
}
