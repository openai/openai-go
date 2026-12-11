package openai_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/responses"
)

// Reuse the same target to check that switching variants clears the old one.
func checkMediaRoundTrips(t *testing.T, targets []any, payloads ...string) {
	t.Helper()
	for _, target := range targets {
		t.Run(fmt.Sprintf("%T", target), func(t *testing.T) {
			for _, raw := range payloads {
				if err := json.Unmarshal([]byte(raw), target); err != nil {
					t.Fatal(err)
				}
				encoded, err := json.Marshal(target)
				if err != nil {
					t.Fatal(err)
				}
				var got, want any
				if err = json.Unmarshal(encoded, &got); err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal([]byte(raw), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("round trip = %s, want %s", encoded, raw)
				}
			}
		})
	}
}

func TestStoredAudioWithoutASourceRoundTrip(t *testing.T) {
	const omitted = `{"role":"user","content":[{"type":"input_audio"}]}`
	const file = `{"role":"user","content":[{"type":"input_audio","file_id":"file-audio"}]}`
	const inline = `{"role":"user","content":[{"type":"input_audio","audio_url":"data:audio/wav;base64,AQID"}]}`
	checkMediaRoundTrips(t, []any{
		&responses.ResponseMediaInputItemUnionParam{},
		&openai.BetaResponseMediaInputItemUnionParam{},
		&responses.ResponseWebsocketInputItemUnionParam{},
		&openai.BetaResponseWebsocketInputItemUnionParam{},
	}, omitted, file, omitted, inline, omitted,
		`{"type":"message","role":"user","content":[{"type":"input_audio"}]}`)
}

func TestResponseInputAudioSourceRoundTrip(t *testing.T) {
	checkMediaRoundTrips(t, []any{
		&responses.ResponseUserInputContentUnionParam{},
		&responses.ResponseInputAudioContentUnionParam{},
		&responses.ResponseWebsocketUserMessageContentContentPartUnionParam{},
		&openai.BetaResponseUserInputContentUnionParam{},
		&openai.BetaResponseInputAudioContentUnionParam{},
		&openai.BetaResponseWebsocketUserMessageContentContentPartUnionParam{},
	}, `{"type":"input_audio","file_id":"file_123"}`,
		`{"type":"input_audio","audio_url":"data:audio/wav;base64,AQID"}`)
}

func TestStoredMediaOmittedFields(t *testing.T) {
	for _, part := range []string{
		`{"type":"input_video_reference","execution":"client"}`,
		`{"type":"input_video_reference","execution":"server"}`,
		`{"type":"input_audio","file_id":"file-audio","format":{"type":"audio/pcm"}}`,
		`{"type":"input_audio","audio_url":"data:audio/pcm;base64,AA==","format":{"type":"audio/pcm"}}`,
	} {
		checkMediaRoundTrips(t, []any{
			&responses.ResponseMediaInputItemUnionParam{},
			&openai.BetaResponseMediaInputItemUnionParam{},
			&responses.ResponseWebsocketInputItemUnionParam{},
			&openai.BetaResponseWebsocketInputItemUnionParam{},
		}, `{"role":"user","content":[`+part+`]}`, `{"type":"message","role":"user","content":[`+part+`]}`)
	}
}

func TestResponseInputTypedVideoReplay(t *testing.T) {
	const video = `{"type":"video_metadata_call","id":"vm_1","call_id":"call_1","execution":"client","video_id":"clip"}`
	const result = `{"type":"video_metadata_call_output","call_id":"call_1","execution":"client","output":"unavailable"}`
	for _, extra := range []string{"", `,{"type":"future_item","value":1}`, `,{"type":null,"id":"msg_1"}`} {
		raw := []byte("[" + video + "," + result + extra + "]")
		var stable responses.ResponseNewParamsInputUnion
		var beta openai.BetaResponseNewParamsInputUnion
		for _, target := range []any{&stable, &beta} {
			if err := json.Unmarshal(raw, target); err != nil {
				t.Fatalf("%T: %v", target, err)
			}
			requireJSONEqual(t, mediaJSON(t, target), raw)
		}
		s, b := stable.OfMediaInputItemList, beta.OfMediaInputItemList
		if len(s) < 2 || s[0].OfVideoMetadataCall == nil || s[1].OfVideoMetadataCallOutput == nil ||
			len(b) < 2 || b[0].OfVideoMetadataCall == nil || b[1].OfVideoMetadataCallOutput == nil {
			t.Errorf("expected typed video replay for %s", raw)
		}
		checkMediaRoundTrips(t, []any{
			&responses.ResponseNewParams{}, &openai.BetaResponseNewParams{},
			&responses.ResponseCompactParams{}, &openai.BetaResponseCompactParams{},
		}, `{"model":"test","input":`+string(raw)+`}`)
	}
}

func TestNullableReferenceTag(t *testing.T) {
	const ref = `{"type":null,"id":"msg_1"}`
	var stable responses.ResponseInputParam
	var beta openai.BetaResponseInputParam
	checkMediaRoundTrips(t, []any{
		&stable, &beta,
		&responses.ResponseNewParamsInputUnion{},
		&openai.BetaResponseNewParamsInputUnion{},
		&responses.ResponsesClientEventResponseCreateInputUnionParam{},
		&openai.BetaResponsesClientEventResponseCreateInputUnionParam{},
	}, "["+ref+"]")
	if len(stable) != 1 || stable[0].OfItemReference == nil || stable[0].OfItemReference.ID != "msg_1" ||
		len(beta) != 1 || beta[0].OfItemReference == nil || beta[0].OfItemReference.ID != "msg_1" {
		t.Fatal("missing typed reference")
	}
	for _, target := range []any{&stable, &beta} {
		for _, bad := range []string{
			`[{"type":null}]`, `[{"type":null,"id":null}]`, `[{"type":null,"role":"user","content":"text"}]`,
			`[{"type":null,"id":"msg_1","role":"user","content":"text"}]`,
		} {
			if err := json.Unmarshal([]byte(bad), target); err == nil {
				t.Errorf("%T accepted %s", target, bad)
			}
		}
	}
}

func TestResponseInputAudioFormatRoundTrip(t *testing.T) {
	const pcm = `{"type":"audio/pcm","sample_rate":24000}`
	checkMediaRoundTrips(t, []any{
		&responses.ResponseInputAudioFormatUnionParam{},
		&openai.BetaResponseInputAudioFormatUnionParam{},
	}, pcm, `{"type":"audio/wav"}`, `{"type":"audio/mpeg"}`, `{"type":"audio/mp4"}`,
		`{"type":"audio/webm"}`, `{"type":"audio/ogg"}`)
	checkMediaRoundTrips(t, []any{
		&responses.ResponseUserInputContentUnionParam{},
		&openai.BetaResponseUserInputContentUnionParam{},
	}, `{"type":"input_audio","audio_url":"data:audio/pcm;base64,AQID","format":`+pcm+`}`)
	checkMediaRoundTrips(t, []any{
		&responses.ResponsesClientEventUnionParam{},
		&openai.BetaResponsesClientEventUnionParam{},
	}, `{"type":"content_part_buffer.create","buffer_id":"buf","content":{"type":"input_audio","format":`+pcm+`}}`)
}

func TestWebsocketUserMessageStringStatusRoundTrip(t *testing.T) {
	const tagged = `[{"type":"message","role":"user","content":"hello","status":"completed"}]`
	checkMediaRoundTrips(t, []any{
		&responses.ResponsesClientEventResponseCreateInputUnionParam{},
		&openai.BetaResponsesClientEventResponseCreateInputUnionParam{},
	}, tagged, `[{"type":"message","role":"user","content":"hello"}]`, tagged)
}

func TestResponseContentPartBufferCreatedFormat(t *testing.T) {
	var stable responses.ResponseContentPartBufferCreatedEvent
	var beta openai.BetaResponseContentPartBufferCreatedEvent
	for _, tc := range []struct {
		format string
		rate   int64
	}{
		{`{"type":"audio/pcm","sample_rate":24000}`, 24000},
		{`{"type":"audio/wav"}`, 0},
		{`{"type":"audio/pcm","sample_rate":16000}`, 16000},
	} {
		data := []byte(`{"type":"content_part_buffer.created","buffer_id":"buf","expires_at":1234,"content":{"type":"input_audio","format":` + tc.format + `}}`)
		for _, event := range []any{&stable, &beta} {
			if err := json.Unmarshal(data, event); err != nil {
				t.Fatal(err)
			}
		}
		check := func(api string, encoded, pcm bool, rate int64, raw string) {
			t.Helper()
			if encoded != (tc.rate == 0) || pcm != (tc.rate != 0) || rate != tc.rate || raw != tc.format {
				t.Errorf("%s %s: encoded=%t pcm=%t rate=%d raw=%s", api, tc.format, encoded, pcm, rate, raw)
			}
		}
		s := stable.Content.Format
		check("stable", s.JSON.OfResponseInputAudioFormatEncodedAudioFormatParam.Valid(),
			s.JSON.OfResponseInputAudioFormatRawAudioFormatParam.Valid(),
			s.OfResponseInputAudioFormatRawAudioFormatParam.SampleRate, s.RawJSON())
		b := beta.Content.Format
		check("beta", b.JSON.OfBetaResponseInputAudioFormatBetaEncodedAudioFormatParam.Valid(),
			b.JSON.OfBetaResponseInputAudioFormatBetaRawAudioFormatParam.Valid(),
			b.OfBetaResponseInputAudioFormatBetaRawAudioFormatParam.SampleRate, b.RawJSON())
	}
}

func TestResponseMediaInputItemRoundTrip(t *testing.T) {
	const (
		metadata       = `{"type":"video_metadata_call","id":"vm_1","call_id":"call_1","execution":"client","video_id":"clip"}`
		metadataOutput = `{"type":"video_metadata_call_output","call_id":"call_1","execution":"server","output":"metadata unavailable"}`
		read           = `{"type":"video_read_call","id":"vr_1","call_id":"call_123","execution":"client","video_id":"clip","status":"completed","start_seconds":0.125,"end_seconds":1.5,"modalities":["frames","audio"],"frames":{"fps":30}}`
		readOutput     = `{"type":"video_read_call_output","call_id":"call_123","execution":"client","status":"completed","output":"read failed"}`
		mediaOutput    = `{"type":"video_read_call_output","call_id":"call_123","execution":"server","status":"completed","output":{"frames":[{"timestamp_seconds":0.125,"image_url":"data:image/jpeg;base64,AAAA"}],"audio":{"start_seconds":0,"audio_url":"data:audio/pcm;base64,AAAA"}}}`
		metadataResult = `{"type":"video_metadata_call_output","call_id":"call_1","execution":"client","output":{"width":800,"height":600,"duration_seconds":4.5,"source_fps":30,"has_audio":true}}`
		legacy         = `{"type":"item_reference","id":"msg_1"}`
		user           = `{"role":"user","content":[{"type":"input_audio","file_id":"file_123"}]}`
		system         = `{"type":"message","role":"system","content":"instructions"}`
		developer      = `{"role":"developer","content":[{"type":"input_text","text":"rules"}]}`
		withStatus     = `{"role":"developer","status":"completed","content":[{"type":"input_text","text":"rules"}]}`
		taggedStatus   = `{"type":"message","role":"developer","status":"completed","content":[{"type":"input_text","text":"rules"}]}`
		assistant      = `{"type":"message","role":"assistant","id":"msg_2","status":"completed","content":[{"type":"output_text","text":"done","annotations":[]}]}`
		text           = `{"role":"user","content":"hello"}`
	)
	checkMediaRoundTrips(t, []any{
		&responses.ResponseMediaInputItemUnionParam{},
		&openai.BetaResponseMediaInputItemUnionParam{},
		&responses.ResponseWebsocketInputItemUnionParam{},
		&openai.BetaResponseWebsocketInputItemUnionParam{},
	}, readOutput, legacy, user, metadata, metadataOutput, read, system, developer, withStatus, taggedStatus, assistant, text, metadataResult, mediaOutput)
	history := "[" + strings.Join([]string{
		system, developer, withStatus, taggedStatus, assistant, text, user, metadata, metadataResult, read, readOutput, legacy,
	}, ",") + "]"
	checkMediaRoundTrips(t, []any{
		&[]responses.ResponseMediaInputItemUnionParam{},
		&[]openai.BetaResponseMediaInputItemUnionParam{},
		&responses.ResponseNewParamsInputUnion{},
		&openai.BetaResponseNewParamsInputUnion{},
		&responses.ResponsesClientEventResponseCreateInputUnionParam{},
		&openai.BetaResponsesClientEventResponseCreateInputUnionParam{},
	}, "["+taggedStatus+"]", history, "["+taggedStatus+"]")
}

func TestResponseMediaInputPreservesUnknownItems(t *testing.T) {
	const (
		future      = `{"type":"future_item","opaque":"keep"}`
		developer   = `{"type":"message","role":"developer","content":"rules","future":true}`
		audio       = `{"type":"message","role":"user","content":[{"type":"input_audio","file_id":"file_123"}]}`
		video       = `{"type":"video_read_call","id":"vr_1","call_id":"call_1","execution":"client","video_id":"clip","status":"completed","start_seconds":0.125,"end_seconds":1.5,"modalities":["frames"],"frames":{"fps":30}}`
		status      = `{"type":"message","role":"user","content":"hello","status":"completed"}`
		statusExtra = `{"type":"message","role":"user","content":"hello","status":"completed","future":true}`
	)
	var stable responses.ResponseNewParamsInputUnion
	var beta openai.BetaResponseNewParamsInputUnion
	var ws responses.ResponsesClientEventResponseCreateInputUnionParam
	var betaWS openai.BetaResponsesClientEventResponseCreateInputUnionParam
	// Extra fields on a known message should lower both lists' scores equally.
	// The original list wins ties and preserves the unknown item verbatim.
	for _, tc := range []struct {
		target any
		legacy func() bool
	}{
		{&stable, func() bool { return stable.OfInputItemList != nil }},
		{&beta, func() bool { return beta.OfInputItemList != nil }},
		{&ws, func() bool { return ws.OfResponse != nil }},
		{&betaWS, func() bool { return betaWS.OfResponse != nil }},
	} {
		if err := json.Unmarshal([]byte("["+developer+","+future+"]"), tc.target); err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(tc.target)
		if err != nil {
			t.Fatal(err)
		}
		var items []json.RawMessage
		if err := json.Unmarshal(encoded, &items); err != nil {
			t.Fatal(err)
		}
		if !tc.legacy() || len(items) != 2 || string(items[1]) != future {
			t.Errorf("%T: want the original input list with an unchanged future item, got %s", tc.target, encoded)
		}
	}
	checkMediaRoundTrips(t, []any{&stable, &beta, &ws, &betaWS},
		"["+future+","+audio+","+video+"]", "["+video+","+audio+","+future+"]")
	checkMediaRoundTrips(t, []any{&ws, &betaWS},
		"["+status+","+future+"]", "["+future+","+status+"]")

	// The WebSocket list matches more fields whether the extra field is on
	// a separate message or on the status-bearing message itself.
	for _, target := range []any{&ws, &betaWS} {
		for _, tc := range []struct {
			raw          string
			index, count int
		}{
			{"[" + status + "," + developer + "]", 0, 2},
			{"[" + developer + "," + status + "]", 1, 2},
			{"[" + statusExtra + "]", 0, 1},
			{`[{"role":"user","content":"hello","status":"completed","future":true}]`, 0, 1},
		} {
			checkMessageStatus(t, target, tc.raw, tc.index, tc.count)
		}
	}
}

func checkMessageStatus(t *testing.T, target any, raw string, index, count int) {
	t.Helper()
	if err := json.Unmarshal([]byte(raw), target); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(target)
	if err != nil {
		t.Fatal(err)
	}
	var messages []struct{ Status string }
	if err := json.Unmarshal(encoded, &messages); err != nil {
		t.Fatal(err)
	}
	if len(messages) != count || messages[index].Status != "completed" {
		t.Errorf("%T: lost message status in %s", target, encoded)
	}
}

func TestResponseStoredMessageSelectsContentForItsRole(t *testing.T) {
	var stable responses.ResponseInputItemUnionParam
	var beta openai.BetaResponseInputItemUnionParam
	for _, raw := range []string{
		`{"type":"message","id":"msg_1","role":"user","status":"completed","content":[{"type":"input_text","text":"hello"}]}`,
		`{"type":"message","id":"msg_2","role":"assistant","status":"completed","content":[{"type":"output_text","text":"hi","annotations":[]}]}`,
	} {
		for _, target := range []any{&stable, &beta} {
			if err := json.Unmarshal([]byte(raw), target); err != nil {
				t.Fatal(err)
			}
		}
		if strings.Contains(raw, `"role":"user"`) {
			if stable.OfInputMessage == nil || len(stable.OfInputMessage.Content) != 1 || stable.OfInputMessage.Content[0].OfInputText == nil ||
				beta.OfInputMessage == nil || len(beta.OfInputMessage.Content) != 1 || beta.OfInputMessage.Content[0].OfInputText == nil {
				t.Errorf("expected typed input text for %s", raw)
			}
		} else if stable.OfOutputMessage == nil || len(stable.OfOutputMessage.Content) != 1 || stable.OfOutputMessage.Content[0].OfOutputText == nil ||
			beta.OfOutputMessage == nil || len(beta.OfOutputMessage.Content) != 1 || beta.OfOutputMessage.Content[0].OfOutputText == nil {
			t.Errorf("expected typed output text for %s", raw)
		}
	}
}

func TestResponseInputRejectsUntaggedMessagesWithInvalidRequiredFields(t *testing.T) {
	for _, target := range []any{
		&responses.ResponseNewParamsInputUnion{},
		&openai.BetaResponseNewParamsInputUnion{},
		&responses.ResponsesClientEventResponseCreateInputUnionParam{},
		&openai.BetaResponsesClientEventResponseCreateInputUnionParam{},
	} {
		for _, raw := range []string{
			`[{"role":"user","content":null}]`,
			`[{"role":null,"content":"hello"}]`,
			`[{"role":null,"content":null}]`,
			`[{"role":"user","content":[{"type":"input_text","text":"keep"},{"type":42}]}]`,
		} {
			if err := json.Unmarshal([]byte(raw), target); err == nil {
				t.Errorf("%T accepted %s", target, raw)
			}
		}
		checkMediaRoundTrips(t, []any{target}, `[{"role":"user","content":"hello"}]`)
	}
}

func TestResponseInputMessageWithExtraFieldRetainsStatus(t *testing.T) {
	for _, target := range []any{
		&responses.ResponseNewParamsInputUnion{},
		&openai.BetaResponseNewParamsInputUnion{},
		&responses.ResponsesClientEventResponseCreateInputUnionParam{},
		&openai.BetaResponsesClientEventResponseCreateInputUnionParam{},
	} {
		for _, tag := range []string{`"type":"message",`, ""} {
			for _, role := range []string{"developer", "user"} {
				raw := `[{` + tag + `"role":"` + role + `","content":[{"type":"input_text","text":"hello"}],"status":"completed","future":true}]`
				checkMessageStatus(t, target, raw, 0, 1)
			}
		}
	}
}

func TestResponseMediaInputItemSelection(t *testing.T) {
	var item responses.ResponseMediaInputItemUnionParam
	for _, tc := range []struct {
		raw      string
		selected func() bool
	}{
		{`{"type":"message","role":"system","content":[{"type":"input_text","text":"rules"}]}`, func() bool {
			return item.OfResponseInputItemUnion != nil && item.OfResponseInputItemUnion.OfMessage != nil
		}},
		{`{"role":"developer","content":[{"type":"input_text","text":"rules"}]}`, func() bool {
			return item.OfResponseInputItemUnion != nil && item.OfResponseInputItemUnion.OfMessage != nil
		}},
		{`{"role":"developer","status":"completed","content":[{"type":"input_text","text":"rules"}]}`, func() bool {
			return item.OfResponseInputItemUnion != nil && item.OfResponseInputItemUnion.OfInputMessage != nil
		}},
		{`{"type":"video_read_call","id":"vr_1","call_id":"call_123","execution":"client","video_id":"clip","status":"completed","start_seconds":0.125,"end_seconds":1.5,"modalities":["audio"],"extra":true}`, func() bool { return item.OfVideoReadCall != nil && item.OfVideoReadCall.CallID == "call_123" }},
		{`{"type":"message","role":"user","content":[{"type":"input_audio","file_id":"file_123"}]}`, func() bool { return item.OfUser != nil }},
		{`{"type":"video_read_call_output","call_id":"call_123","execution":"client","status":"completed","output":"read failed"}`, func() bool { return item.OfVideoReadCallOutput != nil }},
		{`{"type":"video_metadata_call_output","call_id":"call_123","execution":"server","output":"read failed"}`, func() bool { return item.OfVideoMetadataCallOutput != nil }},
	} {
		if err := json.Unmarshal([]byte(tc.raw), &item); err != nil {
			t.Fatal(err)
		}
		if !tc.selected() {
			t.Errorf("wrong item variant for %s: %+v", tc.raw, item)
		}
	}
}

func TestResponseWebsocketInputItemSelection(t *testing.T) {
	const raw = `{"type":"message","role":"user","content":[{"type":"content_part_buffer_reference","buffer_id":"mic"}]}`
	var item responses.ResponseWebsocketInputItemUnionParam
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		t.Fatal(err)
	}
	if item.OfUser == nil {
		t.Errorf("a user buffer reference must select the WebSocket message: %+v", item)
	}
}

func TestVideoMetadataReplayConstructors(t *testing.T) {
	server := responses.ResponseMediaInputItemParamOfVideoMetadataCall("call_1", "server", "vm_1")
	server.OfVideoMetadataCall.FileID = openai.String("file-abc")
	diagnostic := responses.ResponseMediaInputItemParamOfVideoMetadataCallOutput("call_1", "unavailable")
	diagnostic.OfVideoMetadataCallOutput.Execution = "server"

	client := openai.BetaResponseWebsocketInputItemParamOfVideoMetadataCall("call_2", "client", "vm_2")
	client.OfVideoMetadataCall.VideoID = openai.String("clip")
	result := openai.BetaResponseWebsocketInputItemParamOfVideoMetadataCallOutput("call_2", openai.BetaResponseVideoMetadataInputParam{
		Width: 800, Height: 600, DurationSeconds: 4.5, HasAudio: false, SourceFps: openai.Float(30),
	})
	result.OfVideoMetadataCallOutput.Execution = "client"

	for _, tc := range []struct {
		input any
		want  string
	}{
		{responses.ResponseNewParamsInputUnion{OfMediaInputItemList: []responses.ResponseMediaInputItemUnionParam{server, diagnostic}},
			`[{"type":"video_metadata_call","id":"vm_1","call_id":"call_1","execution":"server","file_id":"file-abc"},
			 {"type":"video_metadata_call_output","call_id":"call_1","execution":"server","output":"unavailable"}]`},
		{openai.BetaResponsesClientEventResponseCreateInputUnionParam{OfWebSocketInputItemList: &openai.BetaWebSocketInputItemListParam{client, result}},
			`[{"type":"video_metadata_call","id":"vm_2","call_id":"call_2","execution":"client","video_id":"clip"},
			 {"type":"video_metadata_call_output","call_id":"call_2","execution":"client","output":{"width":800,"height":600,"duration_seconds":4.5,"has_audio":false,"source_fps":30}}]`},
	} {
		requireJSONEqual(t, mediaJSON(t, tc.input), []byte(tc.want))
	}
}
