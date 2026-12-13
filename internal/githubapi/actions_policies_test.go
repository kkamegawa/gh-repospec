package githubapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListActionsPoliciesPaginatesAndFetchesDetails(t *testing.T) {
	var listPage string
	var details int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/octo/demo/actions/policies":
			listPage = r.URL.Query().Get("page")
			if r.URL.Query().Get("has_parents") != "false" {
				t.Errorf("has_parents = %q", r.URL.Query().Get("has_parents"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"policies": []ActionsPolicy{{ID: 1, Name: "one"}}})
		case "/repos/octo/demo/actions/policies/1":
			details++
			_ = json.NewEncoder(w).Encode(ActionsPolicy{ID: 1, Name: "one", Enforcement: "active", Rules: []map[string]any{{"type": "require_lockfile"}}})
		default:
			t.Errorf("unexpected request %s", r.URL.String())
		}
	}))
	defer server.Close()
	client, err := NewClient(server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.ListActionsPolicies(context.Background(), Repository{Owner: "octo", Name: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Rules[0]["type"] != "require_lockfile" || listPage != "1" || details != 1 {
		t.Fatalf("policies=%#v page=%s details=%d", got, listPage, details)
	}
}

func TestActionsPolicyCreateUpdateAndRejectInvalidID(t *testing.T) {
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":9,"name":"lock","enforcement":"active","rules":[{"type":"require_lockfile"}]}`))
	}))
	defer server.Close()
	client, err := NewClient(server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	repo := Repository{Owner: "octo", Name: "demo"}
	if _, err := client.CreateActionsPolicy(context.Background(), repo, ActionsPolicy{Name: "lock"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.UpdateActionsPolicy(context.Background(), repo, 9, ActionsPolicy{Name: "lock"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.UpdateActionsPolicy(context.Background(), repo, 0, ActionsPolicy{}); err == nil {
		t.Fatal("expected invalid ID error")
	}
	if len(methods) != 2 || methods[0] != "POST /repos/octo/demo/actions/policies" || methods[1] != "PUT /repos/octo/demo/actions/policies/9" {
		t.Fatalf("methods=%v", methods)
	}
}
