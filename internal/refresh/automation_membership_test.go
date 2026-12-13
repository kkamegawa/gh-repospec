package refresh

import (
	"slices"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
)

func TestRefreshKeepsDeclaredMembershipsWhenReadIsIncomplete(t *testing.T) {
	t.Parallel()
	current := &config.Config{Agents: &config.AgentsConfig{AutomationTags: []config.AutomationTagConfig{{ID: "t1", Name: "old", AutomationIDs: []string{"a1", "a2"}}}}}
	live := &config.Config{Agents: &config.AgentsConfig{AutomationTags: []config.AutomationTagConfig{{ID: "t1", Name: "new", AutomationIDs: []string{"a1"}, MembershipIncomplete: true}}}}
	plan := computePlan(current, live)
	if plan.Tags == nil || len(plan.Tags.Entries) != 1 {
		t.Fatalf("plan = %#v", plan.Tags)
	}
	got := plan.Tags.Entries[0]
	if got.Name != "new" || !slices.Equal(got.AutomationIDs, []string{"a1", "a2"}) {
		t.Fatalf("tag = %#v", got)
	}
}
