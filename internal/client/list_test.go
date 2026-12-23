package client

import (
	"net/http"
	"testing"

	"terraform-provider-authzed/internal/models"
)

func TestDecodeListResponse(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    []string
		wantErr bool
	}{
		{name: "bare array", body: `[{"id":"a"},{"id":"b"}]`, want: []string{"a", "b"}},
		{name: "empty array", body: `[]`, want: []string{}},
		{name: "null", body: `null`, want: []string{}},
		{name: "wrapped items", body: `{"items":[{"id":"a"}]}`, want: []string{"a"}},
		{name: "wrapped null items", body: `{"items":null}`, want: []string{}},
		{name: "empty object", body: `{}`, want: []string{}},
		{name: "invalid json", body: `not json`, wantErr: true},
		{name: "wrong shape", body: `"a string"`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeListResponse[models.Policy]([]byte(tt.body))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got == nil {
				t.Fatalf("expected non-nil slice")
			}
			if len(got) != len(tt.want) {
				t.Fatalf("expected %d items, got %d", len(tt.want), len(got))
			}
			for i, id := range tt.want {
				if got[i].ID != id {
					t.Errorf("item %d: expected ID %q, got %q", i, id, got[i].ID)
				}
			}
		})
	}
}

// policyListBody matches the bare-array shape returned by
// GET /ps/{id}/access/policies.
const policyListBody = `[
  {
    "id": "apc-1",
    "name": "reader-policy",
    "principalID": "asa-1",
    "roleIDs": ["ar-1"],
    "permissionsSystemID": "ps-123",
    "createdAt": "2026-01-01T00:00:00Z",
    "creator": "someone",
    "updatedAt": "2026-01-01T00:00:00Z",
    "updater": "someone"
  }
]`

func TestListPoliciesDecodesBareArray(t *testing.T) {
	c := newMaterializeTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ps/ps-123/access/policies" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(policyListBody))
	}))

	policies, err := c.ListPolicies("ps-123")
	if err != nil {
		t.Fatalf("ListPolicies failed: %v", err)
	}
	if len(policies) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(policies))
	}
	p := policies[0]
	if p.ID != "apc-1" || p.Name != "reader-policy" || p.PrincipalID != "asa-1" {
		t.Errorf("unexpected policy: %+v", p)
	}
	if len(p.RoleIDs) != 1 || p.RoleIDs[0] != "ar-1" {
		t.Errorf("unexpected roleIDs: %v", p.RoleIDs)
	}
}

func TestListTokensDecodesBareArray(t *testing.T) {
	c := newMaterializeTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/ps/ps-123/access/service-accounts/asa-1/tokens" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":"atk-1","name":"ci","permissionsSystemID":"ps-123","serviceAccountID":"asa-1"}]`))
	}))

	tokens, err := c.ListTokens("ps-123", "asa-1")
	if err != nil {
		t.Fatalf("ListTokens failed: %v", err)
	}
	if len(tokens) != 1 || tokens[0].ID != "atk-1" || tokens[0].Name != "ci" {
		t.Fatalf("unexpected tokens: %+v", tokens)
	}
}
