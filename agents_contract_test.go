package openai_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

func TestAgentsIDListPaginationPreservesFilters(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		filters url.Values
		list    func(openai.Client) ([]string, error)
	}{
		{
			"sessions", "/agents/sessions", url.Values{"limit": {"1"}, "order": {"asc"}},
			func(c openai.Client) ([]string, error) {
				return collectAgentIDs(c.Beta.Agents.Sessions.ListAutoPaging(context.Background(), openai.BetaAgentSessionListParams{Limit: openai.Int(1), Order: "asc"}), func(v openai.AgentSession) string { return v.ID })
			},
		},
		{
			"memory notes", "/agents/memory_stores/mem_test/notes", url.Values{"limit": {"1"}},
			func(c openai.Client) ([]string, error) {
				notes := c.Beta.Agents.MemoryStores.Notes.ListAutoPaging(context.Background(), "mem_test", openai.BetaAgentMemoryStoreNoteListParams{Limit: openai.Int(1)})
				return collectAgentIDs(notes, func(v openai.MemoryNoteMetadata) string { return v.ID })
			},
		},
		{
			"vaults", "/vaults", url.Values{"limit": {"1"}, "status": {"archived"}},
			func(c openai.Client) ([]string, error) {
				return collectAgentIDs(c.Beta.Agents.Vaults.ListAutoPaging(context.Background(), openai.BetaAgentVaultListParams{Limit: openai.Int(1), Status: openai.VaultStatusFilterUnionParam{OfStatus: openai.Opt(openai.VaultStatusArchived)}}), func(v openai.Vault) string { return v.ID })
			},
		},
		{
			"credentials", "/vaults/vault_test/credentials", url.Values{"limit": {"1"}, "status[]": {"active", "archived"}},
			func(c openai.Client) ([]string, error) {
				return collectAgentIDs(c.Beta.Agents.Vaults.Credentials.ListAutoPaging(context.Background(), "vault_test", openai.BetaAgentVaultCredentialListParams{Limit: openai.Int(1), Status: openai.VaultStatusFilterUnionParam{OfArrayOfStatuses: []openai.VaultStatus{openai.VaultStatusActive, openai.VaultStatusArchived}}}), func(v openai.Credential) string { return v.ID })
			},
		},
		{
			"items", "/agents/sessions/session_test/items", url.Values{"limit": {"1"}, "order": {"asc"}},
			func(c openai.Client) ([]string, error) {
				return collectAgentIDs(c.Beta.Agents.Sessions.Items.ListAutoPaging(context.Background(), "session_test", openai.BetaAgentSessionItemListParams{Limit: openai.Int(1), Order: "asc"}), func(v openai.AgentSessionItemUnion) string { return v.ID })
			},
		},
		{
			"turns", "/agents/sessions/session_test/turns", url.Values{"limit": {"1"}, "order": {"asc"}},
			func(c openai.Client) ([]string, error) {
				return collectAgentIDs(c.Beta.Agents.Sessions.Turns.ListAutoPaging(context.Background(), "session_test", openai.BetaAgentSessionTurnListParams{Limit: openai.Int(1), Order: "asc"}), func(v openai.Turn) string { return v.ID })
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if requests > 2 {
					t.Error("pagination fetched beyond has_more=false")
					http.Error(w, "unexpected page", http.StatusBadRequest)
					return
				}
				if r.Method != http.MethodGet || r.URL.Path != tc.path {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("OpenAI-Beta") != "agents=v1" {
					t.Error("missing Managed Agents beta header")
				}
				want := url.Values{}
				for key, values := range tc.filters {
					want[key] = values
				}
				if requests == 2 {
					want.Set("after", "resource_1")
				}
				if got := r.URL.Query(); !reflect.DeepEqual(got, want) {
					t.Errorf("page %d query = %v; want %v", requests, got, want)
				}
				id := "resource_1"
				if requests == 2 {
					id = "resource_2"
				}
				w.Header().Set("Content-Type", "application/json")
				page := map[string]any{
					"object": "list", "data": []map[string]string{{"id": id}},
					"first_id": id, "last_id": id, "has_more": requests == 1,
				}
				if tc.name == "items" {
					page["after"] = id
				}
				if tc.name == "turns" {
					page["last_id"] = id
				}
				if err := json.NewEncoder(w).Encode(page); err != nil {
					t.Errorf("write page: %v", err)
				}
			}))
			defer server.Close()
			client := openai.NewClient(option.WithAPIKey("test-key"), option.WithUnsafeAllowHTTP(), option.WithBaseURL(server.URL), option.WithMaxRetries(0))
			ids, err := tc.list(client)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(ids, []string{"resource_1", "resource_2"}) || requests != 2 {
				t.Fatalf("IDs = %v, requests = %d; want two IDs from two pages", ids, requests)
			}
		})
	}
}

func collectAgentIDs[T any](pager interface {
	Next() bool
	Current() T
	Err() error
}, id func(T) string) ([]string, error) {
	var ids []string
	for pager.Next() {
		ids = append(ids, id(pager.Current()))
	}
	return ids, pager.Err()
}

func TestAgentsStoreResponses(t *testing.T) {
	const first = `{"object":"page","data":[],"next":"resume","has_more":true}`
	const stores = `{"object":"page","next":null,"has_more":false,"data":[
		{"id":"a","created_at":1,"name":"Research","metadata":{"topic":"biology"}},
		{"id":"b","created_at":2,"name":null,"metadata":null}]}`
	const tools = `[{"type":"memory","store_id":"mem","memory_store_id":"mem","instructions":"Keep notes"},{"type":"history","store_id":"hist"}]`
	const unset = `[{"type":"memory","store_id":null,"instructions":null},{"type":"history","store_id":null}]`
	const cleared = `[{"type":"memory","store_id":null,"memory_store_id":null,"instructions":null},{"type":"history","store_id":null}]`
	responses := map[string]string{
		"/agents/memory_stores":                            first,
		"/agents/memory_stores?page=resume":                stores,
		"/agents/history_stores":                           first,
		"/agents/history_stores?page=resume":               stores,
		"/agents":                                          `{"data":[{"tools":` + tools + `},{"tools":` + cleared + `}]}`,
		"/agents/history_stores/hist/sessions":             first,
		"/agents/history_stores/hist/sessions?page=resume": `{"data":[{"agent":{"tools":` + tools + `}},{"agent":{"tools":` + unset + `}}],"next":null,"has_more":false}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := responses[r.URL.RequestURI()]
		if r.Method != http.MethodGet || !ok {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(body)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	client := openai.NewClient(option.WithAPIKey("test-key"), option.WithUnsafeAllowHTTP(), option.WithBaseURL(server.URL), option.WithMaxRetries(0))
	agents := client.Beta.Agents

	memory := agents.MemoryStores.ListAutoPaging(t.Context(), openai.BetaAgentMemoryStoreListParams{})
	if !memory.Next() || memory.Current().Name != "Research" || memory.Current().Metadata["topic"] != "biology" {
		t.Fatalf("expected named memory store, got %+v (%v)", memory.Current(), memory.Err())
	}
	if !memory.Next() || memory.Current().JSON.Name.Valid() || memory.Current().JSON.Metadata.Valid() {
		t.Fatalf("expected null memory store fields, got %+v (%v)", memory.Current(), memory.Err())
	}
	history := agents.HistoryStores.ListAutoPaging(t.Context(), openai.BetaAgentHistoryStoreListParams{})
	if !history.Next() || history.Current().Name != "Research" || history.Current().Metadata["topic"] != "biology" {
		t.Fatalf("expected named history store, got %+v (%v)", history.Current(), history.Err())
	}
	if !history.Next() || history.Current().JSON.Name.Valid() || history.Current().JSON.Metadata.Valid() {
		t.Fatalf("expected null history store fields, got %+v (%v)", history.Current(), history.Err())
	}

	saved, err := agents.List(t.Context(), openai.BetaAgentListParams{})
	if err != nil {
		t.Fatal(err)
	}
	sessions := agents.HistoryStores.Sessions.ListAutoPaging(t.Context(), "hist", openai.BetaAgentHistoryStoreSessionListParams{})
	for i, agent := range saved.Data {
		if !sessions.Next() {
			t.Fatalf("missing session %d: %v", i, sessions.Err())
		}
		persisted, session := agent.Tools, sessions.Current().Agent.Tools
		if len(persisted) != 2 || len(session) != 2 {
			t.Fatal("expected memory and history tools on the agent and session")
		}
		if i == 0 {
			if persisted[0].AsMemory().StoreID != "mem" || persisted[0].MemoryStoreID != "mem" ||
				persisted[0].AsMemory().Instructions != "Keep notes" || persisted[1].AsHistory().StoreID != "hist" {
				t.Errorf("unexpected agent tools: %+v", persisted)
			}
			if session[0].AsMemory().StoreID != "mem" || session[0].MemoryStoreID != "mem" ||
				session[0].AsMemory().Instructions != "Keep notes" || session[1].AsHistory().StoreID != "hist" {
				t.Errorf("unexpected session tools: %+v", session)
			}
		} else if persisted[0].JSON.MemoryStoreID.Raw() != "null" || session[0].JSON.MemoryStoreID.Raw() != "" ||
			persisted[0].JSON.StoreID.Valid() || persisted[0].JSON.Instructions.Valid() || persisted[1].JSON.StoreID.Valid() ||
			session[0].JSON.StoreID.Valid() || session[0].JSON.Instructions.Valid() || session[1].JSON.StoreID.Valid() {
			t.Error("null tool fields should be unset")
		}
	}
	if len(saved.Data) != 2 || sessions.Next() || sessions.Err() != nil {
		t.Fatalf("expected two agents and two sessions: %v", sessions.Err())
	}
}
