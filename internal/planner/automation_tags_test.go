package planner

import (
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

func TestAutomationTagIdentityAndMembership(t *testing.T) {
	t.Parallel()
	one := githubapi.AgentAutomationTag{ID: "1", Name: "Release", Description: "retain", Version: "v1"}
	two := one
	two.ID = "2"
	want := config.AutomationTagConfig{Name: one.Name}
	if w, err := prepareTag(want, nil, nil); err != nil || w.state != ChangeCreate {
		t.Fatal(w, err)
	}
	catalog := []githubapi.AgentAutomationTag{one, two}
	if _, err := prepareTag(want, catalog, nil); err == nil {
		t.Fatal("ambiguous name accepted")
	}
	want.ID = "missing"
	if _, err := prepareTag(want, catalog, nil); err == nil {
		t.Fatal("missing id accepted")
	}
	want.ID = one.ID
	want.AutomationIDs = []string{"abc"}
	live := []githubapi.AgentAutomation{{ID: "abc", TagIDs: []string{"1"}, UnavailableTagIDs: []string{}, TagMembershipVersion: "v2"}}
	w, err := prepareTag(want, catalog, live)
	if err != nil || w.state != ChangeNoop || w.tag.Description != "retain" || len(w.members) != 0 {
		t.Fatal(w, err)
	}
	live[0].TagIDs = []string{"2"}
	if _, err := prepareTag(want, catalog, live); err == nil {
		t.Fatal("conflicting membership accepted")
	}
	live[0].TagIDs = []string{}
	w, err = prepareTag(want, catalog, live)
	if err != nil || len(w.members) != 1 || w.members[0].TagMembershipVersion != "v2" {
		t.Fatal(w, err)
	}
	live[0].UnavailableTagIDs = []string{"hidden"}
	if _, err := prepareTag(want, catalog, live); err == nil {
		t.Fatal("hidden membership accepted")
	}
}
