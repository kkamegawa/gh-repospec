package githubapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAgentAutomationEndpointsUseAgentPathsAndMembershipVersions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path[:min(len(r.URL.Path), 18)] != "/agents/repos/octo" {
			t.Errorf("path = %q, want /agents/repos prefix", r.URL.Path)
		}
		switch r.URL.Path {
		case "/agents/repos/octo/demo/automation-tags":
			if r.Method == http.MethodPost {
				_ = json.NewEncoder(w).Encode(AgentAutomationTag{ID: "tag-1", Name: "Release", Version: "tag-v1"})
			} else {
				_, _ = w.Write([]byte(`{"total_count":1,"tags":[{"id":"tag-1","name":"Release","version":"tag-v1"}]}`))
			}
		case "/agents/repos/octo/demo/automation-tags/tag-1":
			_ = json.NewEncoder(w).Encode(AgentAutomationTag{ID: "tag-1", Name: "Release", Version: "tag-v2"})
		case "/agents/repos/octo/demo/automations":
			if r.URL.Query().Get("is_tag_membership_included") != "true" || r.URL.Query().Get("page") != "1" {
				t.Errorf("query = %v", r.URL.Query())
			}
			_, _ = w.Write([]byte(`{"automations":[{"id":"auto-1","tag_ids":["tag-1"],"unavailable_tag_ids":["gone"],"tag_membership_version":"member-v1"}]}`))
		case "/agents/repos/octo/demo/automations/configuration":
			_, _ = w.Write([]byte(`{"automations_enabled":true,"can_manage_automations":true,"allow_read_access_triggers":false,"require_trigger_scoped_writes":true}`))
		case "/agents/repos/octo/demo/automations/auto-1/tags/tag-1":
			if r.Method != http.MethodPut {
				t.Errorf("method = %s", r.Method)
			}
			_, _ = w.Write([]byte(`{"automation_id":"auto-1","tag_ids":["tag-1"],"unavailable_tag_ids":[],"version":"member-v2"}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := NewClient(server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	repo := Repository{Owner: "octo", Name: "demo"}
	tags, err := client.ListAgentAutomationTags(ctx, repo)
	if err != nil || len(tags.Tags) != 1 || tags.Tags[0].Version != "tag-v1" {
		t.Fatalf("ListAgentAutomationTags() = %#v, %v", tags, err)
	}
	if _, err := client.CreateAgentAutomationTag(ctx, repo, "Release", "", "key"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.UpdateAgentAutomationTag(ctx, repo, AgentAutomationTag{ID: "tag-1", Name: "Release", Version: "tag-v1"}); err != nil {
		t.Fatal(err)
	}
	automations, err := client.ListAgentAutomations(ctx, repo)
	if err != nil || len(automations.Automations) != 1 || automations.Automations[0].TagMembershipVersion != "member-v1" || automations.Automations[0].UnavailableTagIDs[0] != "gone" {
		t.Fatalf("ListAgentAutomations() = %#v, %v", automations, err)
	}
	configuration, err := client.GetAutomationConfiguration(ctx, repo)
	if err != nil || !configuration.Enabled || !configuration.CanManage || !configuration.RequireTriggerScopedWrites {
		t.Fatalf("GetAutomationConfiguration() = %#v, %v", configuration, err)
	}
	membership, err := client.SetAgentAutomationTag(ctx, repo, "auto-1", "tag-1", "member-v1")
	if err != nil || membership.Version != "member-v2" {
		t.Fatalf("SetAgentAutomationTag() = %#v, %v", membership, err)
	}
}
