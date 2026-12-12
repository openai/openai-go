package openai_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/packages/param"
)

func TestAgentSessionExpiration(t *testing.T) {
	const policy = `{"anchor":"last_active_at","minutes":37}`
	set := openai.AgentSessionExpirationParam{Minutes: 37}
	clear := param.NullStruct[openai.AgentSessionExpirationParam]()
	for _, tc := range []struct {
		name         string
		create       bool
		expiresAfter openai.AgentSessionExpirationParam
		request      string
		response     string
	}{
		{name: "create omitted", create: true},
		{name: "create null", create: true, expiresAfter: clear, request: "null", response: "null"},
		{name: "create policy", create: true, expiresAfter: set, request: policy, response: policy},
		{name: "metadata update preserves policy", response: policy},
		{name: "replace policy", expiresAfter: set, request: policy, response: policy},
		{name: "clear policy", expiresAfter: clear, request: "null", response: "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := "{}"
			if tc.response != "" {
				response = `{"expires_after":` + tc.response + `}`
			}
			var session *openai.AgentSession
			req := captureRequest(t, func(client openai.Client) error {
				var err error
				if tc.create {
					session, err = client.Beta.Agents.Sessions.New(t.Context(), openai.BetaAgentSessionNewParams{
						Environment:  openai.EnvironmentParamUnion{OfParamNone: &openai.EnvironmentParamNone{}},
						ExpiresAfter: tc.expiresAfter,
					})
				} else {
					session, err = client.Beta.Agents.Sessions.Update(t.Context(), "session_synthetic", openai.BetaAgentSessionUpdateParams{
						Metadata:     map[string]string{"purpose": "test"},
						ExpiresAfter: tc.expiresAfter,
					})
				}
				return err
			}, response)
			path := "/v1/agents/sessions"
			if !tc.create {
				path += "/session_synthetic"
			}
			if req.Method != http.MethodPost || req.URL.Path != path {
				t.Errorf("request = %s %s, want POST %s", req.Method, req.URL.Path, path)
			}
			var body map[string]json.RawMessage
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if tc.request == "" {
				if got, present := body["expires_after"]; present {
					t.Errorf("expires_after = %s, want omitted", got)
				}
			} else {
				requireJSONEqual(t, body["expires_after"], []byte(tc.request))
			}
			if tc.response == policy {
				if session.ExpiresAfter.Minutes != 37 || session.ExpiresAfter.Anchor != "last_active_at" || !session.JSON.ExpiresAfter.Valid() {
					t.Errorf("expires_after = %+v, want %s", session.ExpiresAfter, policy)
				}
			} else if session.JSON.ExpiresAfter.Valid() || session.JSON.ExpiresAfter.Raw() != tc.response {
				t.Errorf("expires_after = %q, want %q", session.JSON.ExpiresAfter.Raw(), tc.response)
			}
		})
	}
}

func TestAgentSessionExpiredEvent(t *testing.T) {
	event := agentEvent("expired", "event_synthetic", `,"session":{"id":"session","expires_after":{"anchor":"last_active_at","minutes":37}}`)
	foreign := agentEvent("expired", "foreign", `,"session":{"id":"other"}`)
	server, client := newAgentHelperServer(t, foreign, event)
	server.eof = true
	stream := client.Beta.Agents.Sessions.Stream(t.Context(), "session", openai.AgentSessionStreamParams{Input: "hello"})
	t.Cleanup(func() {
		if err := stream.Close(); err != nil {
			t.Errorf("Close(): %v", err)
		}
	})
	if !stream.Next() || stream.Current().EventID != "foreign" {
		t.Fatalf("missing other session event: %v", stream.Err())
	}
	if !stream.Next() {
		t.Fatalf("missing expiration event: %v", stream.Err())
	}
	current := stream.Current()
	expired, ok := current.AsAny().(openai.AgentSessionExpiredEvent)
	if !ok || expired.EventID != "event_synthetic" || expired.Session.ID != "session" || expired.Session.ExpiresAfter.Minutes != 37 {
		t.Fatalf("unexpected expiration event: %s", current.RawJSON())
	}
	if stream.Next() || stream.Err() != nil {
		t.Errorf("expected clean end of stream, error = %v", stream.Err())
	}
}
