package openai_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	openai "github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/ssestream"
)

const budgetWarningType = "agent.session.budget_consumed_percentage"

func budgetWarningEvent(id string, threshold int) string {
	return fmt.Sprintf(`{"type":%q,"event_id":%q,"session_id":"session","threshold_percentage":%d,"spend_control":{"limit":10000,"currency":"usd"}}`, budgetWarningType, id, threshold)
}

func TestAgentSessionBudgetWarningStreaming(t *testing.T) {
	payloads := []string{
		budgetWarningEvent("warning-75", 75),
		budgetWarningEvent("warning-75", 75),
		budgetWarningEvent("warning-90", 90),
		`{"type":"agent.session.future_warning","event_id":"future"}`,
		agentEvent("turn.output_text.delta", "output", `,"session_id":"session","turn_id":"turn","delta":"hello"`),
		budgetEvent("reached", "session"),
	}
	for _, mode := range []string{"create", "events"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				method, path := http.MethodGet, "/agents/sessions/session/events"
				if mode == "create" {
					method, path = http.MethodPost, "/agents/sessions"
					var body map[string]any
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["stream"] != true {
						t.Errorf("creation body=%v, error=%v", body, err)
					}
				}
				if r.Method != method || r.URL.Path != path {
					t.Errorf("request=%s %s, want %s %s", r.Method, r.URL.Path, method, path)
				}
				if got := r.Header.Get("OpenAI-Agents-Event-Version"); got != "" {
					t.Errorf("unexpected event version header %q", got)
				}
				w.Header().Set("Content-Type", "text/event-stream")
				for _, payload := range payloads {
					_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
				}
			}))
			defer server.Close()
			client := openai.NewClient(option.WithBaseURL(server.URL), option.WithHTTPClient(server.Client()), option.WithAPIKey("synthetic"), option.WithMaxRetries(0))
			var stream *ssestream.Stream[openai.AgentSessionEventUnion]
			if mode == "create" {
				stream = client.Beta.Agents.Sessions.NewStreaming(t.Context(), openai.BetaAgentSessionNewParams{
					Environment: openai.EnvironmentParamUnion{OfParamNone: &openai.EnvironmentParamNone{}},
				})
			} else {
				stream = client.Beta.Agents.Sessions.Events.StreamStreaming(t.Context(), "session")
			}
			defer func() { _ = stream.Close() }()
			var ids []string
			for stream.Next() {
				event := stream.Current()
				ids = append(ids, event.EventID)
				switch event.EventID {
				case "warning-75", "warning-90":
					warning, ok := event.AsAny().(openai.AgentSessionBudgetConsumedPercentageEvent)
					wantThreshold := int64(75)
					if event.EventID == "warning-90" {
						wantThreshold = 90
					}
					if !ok || warning.EventID != event.EventID || warning.SessionID != "session" || warning.ThresholdPercentage != wantThreshold || warning.SpendControl.Limit != 10000 || warning.SpendControl.Currency != "usd" {
						t.Fatalf("warning type=%T payload=%#v", event.AsAny(), warning)
					}
					if !warning.JSON.EventID.Valid() || !warning.JSON.SessionID.Valid() || !warning.JSON.ThresholdPercentage.Valid() || !warning.JSON.SpendControl.Valid() || !warning.SpendControl.JSON.Currency.Valid() || !warning.SpendControl.JSON.Limit.Valid() {
						t.Fatalf("warning presence metadata=%#v spend=%#v", warning.JSON, warning.SpendControl.JSON)
					}
				case "future":
					if event.Type != "agent.session.future_warning" || event.AsAny() != nil {
						t.Fatalf("unknown event=%#v variant=%T", event, event.AsAny())
					}
				case "output":
					if event.AsAgentSessionTurnOutputTextDelta().Delta != "hello" {
						t.Fatalf("output event=%#v", event)
					}
				case "reached":
					reached, ok := event.AsAny().(openai.AgentSessionBudgetReachedEvent)
					if !ok || reached.Session.ID != "session" || reached.Session.Status != "budget_reached" {
						t.Fatalf("budget reached type=%T payload=%#v", event.AsAny(), reached)
					}
				}
			}
			if err := stream.Err(); err != nil {
				t.Fatal(err)
			}
			want := []string{"warning-75", "warning-75", "warning-90", "future", "output", "reached"}
			if !reflect.DeepEqual(ids, want) {
				t.Fatalf("event IDs=%v, want %v", ids, want)
			}
		})
	}
}

func TestAgentSessionBudgetWarningHelperReplay(t *testing.T) {
	events := []string{
		budgetWarningEvent("warning-75", 75),
		budgetWarningEvent("warning-75", 75),
		budgetWarningEvent("warning-90", 90),
		agentCreated("created", "turn", "null"),
		agentEvent("turn.output_text.delta", "output", `,"session_id":"session","turn_id":"turn","delta":"hello"`),
	}
	events = append(events, agentEnd("turn")...)
	_, client := newAgentHelperServer(t, events...)
	stream := client.Beta.Agents.Sessions.Stream(t.Context(), "session", openai.AgentSessionStreamParams{Input: "hello"})
	defer func() { _ = stream.Close() }()
	var ids []string
	for stream.Next() {
		ids = append(ids, stream.Current().EventID)
	}
	if err := stream.Err(); err != nil {
		t.Fatal(err)
	}
	want := []string{"warning-75", "warning-90", "created", "output", "done-turn", "idle-turn"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("helper event IDs=%v, want %v", ids, want)
	}
}
