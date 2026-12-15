package realtime_test

import (
	"encoding/json"
	"testing"

	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/realtime"
	"github.com/tidwall/gjson"
)

func TestCallAcceptLiveTranscriptionManualTurns(t *testing.T) {
	request := realtime.CallAcceptParams{
		RealtimeSessionCreateRequest: realtime.RealtimeSessionCreateRequestParam{
			Model: realtime.RealtimeSessionCreateRequestModelGPTRealtime2_1,
			Audio: realtime.RealtimeAudioConfigParam{
				Input: realtime.RealtimeAudioConfigInputParam{
					Transcription: realtime.AudioTranscriptionParam{
						Model:     realtime.AudioTranscriptionModelGPTLiveTranscribe,
						Languages: []string{"en"},
					},
					TurnDetection: param.NullStruct[realtime.RealtimeAudioInputTurnDetectionUnionParam](),
				},
			},
		},
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"type":                                `"realtime"`,
		"model":                               `"gpt-realtime-2.1"`,
		"audio.input.transcription.model":     `"gpt-live-transcribe"`,
		"audio.input.transcription.languages": `["en"]`,
		"audio.input.turn_detection":          "null",
		"audio.input.transcription.language":  "",
		"include":                             "",
	} {
		if got := gjson.GetBytes(body, path).Raw; got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
}
