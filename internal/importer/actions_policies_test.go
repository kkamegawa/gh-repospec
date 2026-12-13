package importer

import (
	"context"
	"testing"

	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

type policyImportReader struct {
	*fakeReader
	policies []githubapi.ActionsPolicy
	err      error
}

func (r *policyImportReader) ListActionsPolicies(context.Context, githubapi.Repository) ([]githubapi.ActionsPolicy, error) {
	return r.policies, r.err
}

func TestImportActionsPoliciesSkipsInheritedAndReportsAmbiguousAndUnsupported(t *testing.T) {
	r := &policyImportReader{fakeReader: &fakeReader{repository: githubapi.RepositoryInfo{Private: true}}, policies: []githubapi.ActionsPolicy{
		{ID: 1, Name: "org-policy", SourceType: "Organization", Enforcement: "active", Rules: []map[string]any{{"type": "require_lockfile"}}},
		{ID: 2, Name: "duplicate", SourceType: "Repository", Enforcement: "active", Rules: []map[string]any{{"type": "require_lockfile"}}},
		{ID: 3, Name: "duplicate", SourceType: "Repository", Enforcement: "active", Rules: []map[string]any{{"type": "require_lockfile"}}},
		{ID: 4, Name: "unsupported", SourceType: "Repository", Enforcement: "active", Conditions: map[string]any{"repository_name": map[string]any{"include": []any{"x"}}}, Rules: []map[string]any{{"type": "require_lockfile"}}},
	}}
	cfg, diagnostics, err := importActions(context.Background(), r, githubapi.Repository{Owner: "o", Name: "r"}, githubapi.RepositoryInfo{Private: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Policies) != 0 {
		t.Fatalf("imported policies = %#v", cfg.Policies)
	}
	seen := map[string]bool{}
	for _, d := range diagnostics {
		seen[d.Resource] = true
	}
	if !seen["actions.policies.duplicate"] || !seen["actions.policies.unsupported"] {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if seen["actions.policies.org-policy"] {
		t.Fatalf("inherited policy should be omitted: %#v", diagnostics)
	}
}

func TestImportActionsPoliciesPreservesWorkflowAndExistingRules(t *testing.T) {
	r := &policyImportReader{fakeReader: &fakeReader{repository: githubapi.RepositoryInfo{Private: true}}, policies: []githubapi.ActionsPolicy{{ID: 8, Name: "ci", SourceType: "Repository", Enforcement: "active", Conditions: map[string]any{"workflow_path": map[string]any{"include": []any{"ci.yml"}, "exclude": []any{"old.yml"}}}, Rules: []map[string]any{{"type": "require_lockfile"}, {"type": "restrict_action_events", "parameters": map[string]any{"allowed_events": []any{"push"}}}}}}}
	cfg, _, err := importActions(context.Background(), r, githubapi.Repository{Owner: "o", Name: "r"}, githubapi.RepositoryInfo{Private: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Policies) != 1 {
		t.Fatalf("policies = %#v", cfg.Policies)
	}
	p := cfg.Policies[0]
	if p.WorkflowPath == nil || len(p.WorkflowPath.Include) != 1 || p.WorkflowPath.Include[0] != "ci.yml" || len(p.WorkflowPath.Exclude) != 1 || len(p.Rules) != 2 {
		t.Fatalf("policy round-trip lost fields: %#v", p)
	}
}
