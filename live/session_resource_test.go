package live

import (
	"bytes"
	"encoding/json"
	"testing"
)

// Callers can construct these v4 response types positionally.
var _ = func(s SessionResource) SessionResource {
	return SessionResource{
		s.ID, s.ExpiresAt, s.Model, s.Status, s.Audio, s.Client, s.Delegation,
		s.Input, s.Instructions, s.SafetyIdentifier, s.Store, s.Triggers, s.JSON,
	}
}

var _ = func(r ResponsesDelegationConfig) ResponsesDelegationConfig {
	return ResponsesDelegationConfig{
		r.Model, r.Instructions, r.MaxOutputTokens, r.ParallelToolCalls,
		r.Reasoning, r.ServiceTier, r.Text, r.ToolChoice, r.Tools, r.JSON,
	}
}

func TestSessionResourceStartupSettings(t *testing.T) {
	for _, tc := range []struct {
		name, speech, audio string
		wantSpeech          SpeechEagerness
		wantAudio           bool
	}{
		{"older snapshot", "", "", "", false},
		{"disabled", `,"speech_eagerness":"low"`, `,"include_input_audio":false`, SpeechEagernessLow, false},
		{"enabled", `,"speech_eagerness":"high"`, `,"include_input_audio":true`, SpeechEagernessHigh, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := `{"model":"test"` + tc.audio + "}"
			snapshot := `{"id":"live_test","model":"gpt-live-1.1","expires_at":123,"status":"active"` +
				tc.speech + `,"delegation":{"type":"responses","responses":` + settings + "}}"
			var session SessionResource
			if err := json.Unmarshal([]byte(snapshot), &session); err != nil {
				t.Fatal(err)
			}
			speech, err := session.SpeechEagerness()
			if err != nil || (speech != nil) != (tc.speech != "") || (speech != nil && *speech != tc.wantSpeech) {
				t.Fatalf("unexpected speech eagerness for %s: %v", snapshot, err)
			}
			r := session.Delegation.AsSessionResourceDelegationResponses().Responses
			audio, err := r.IncludeInputAudio()
			if err != nil || (audio != nil) != (tc.audio != "") || (audio != nil && *audio != tc.wantAudio) {
				t.Fatalf("unexpected audio setting for %s: %v", settings, err)
			}
			if session.RawJSON() != snapshot || r.RawJSON() != settings {
				t.Fatal("original startup settings changed")
			}
			replay, err := json.Marshal(r.ToParam())
			if err != nil || string(replay) != settings {
				t.Fatalf("delegation replay = %s, error = %v", replay, err)
			}
			if tc.speech == "" && tc.audio == "" {
				b, err := json.Marshal(session)
				if err != nil {
					t.Fatal(err)
				}
				if bytes.Contains(b, []byte(`"speech_eagerness"`)) || bytes.Contains(b, []byte(`"include_input_audio"`)) {
					t.Error("replayed snapshot added missing startup settings")
				}
			}
		})
	}
}

func TestSessionResourceLatestSnapshot(t *testing.T) {
	var session SessionResource
	var settings ResponsesDelegationConfig
	for _, input := range []struct{ session, delegation string }{
		{`{"speech_eagerness":"high"}`, `{"include_input_audio":true}`},
		{`{}`, `{}`},
	} {
		if err := json.Unmarshal([]byte(input.session), &session); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(input.delegation), &settings); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := session.SpeechEagerness(); got != nil || err != nil {
		t.Errorf("earlier speech eagerness survived: %v, %v", got, err)
	}
	if got, err := settings.IncludeInputAudio(); got != nil || err != nil {
		t.Errorf("earlier audio setting survived: %v, %v", got, err)
	}
}
