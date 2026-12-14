package openai_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/conversations"
	"github.com/openai/openai-go/v4/responses"
)

// The constraint and typed map catch source breaks. An interface key can also
// panic at run time if a decoded union holds an unhashable value.
func decodeComparableMedia[T comparable](t *testing.T, raw string) T {
	t.Helper()
	var value T
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatal(err)
	}
	copy := value
	typed := map[T]bool{value: true}
	dynamic := map[any]bool{value: true}
	if value != copy || !typed[copy] || !dynamic[copy] {
		t.Fatalf("%T no longer works as a map key", value)
	}
	return value
}

func mediaJSON(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func TestResponseMediaContentCompatibility(t *testing.T) {
	const text = `{"type":"input_text","text":"hello"}`
	stable := decodeComparableMedia[responses.ResponseInputContentUnion](t, text)
	beta := decodeComparableMedia[openai.BetaResponseInputContentUnion](t, text)
	for _, item := range []any{stable, beta} {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(mediaJSON(t, item), &fields); err != nil {
			t.Fatal(err)
		}
		if string(fields["text"]) != `"hello"` || string(fields["type"]) != `"input_text"` {
			t.Fatalf("lost text in %T", item)
		}
		for _, key := range []string{"audio_url", "format", "execution", "video_id"} {
			if _, found := fields[key]; found {
				t.Errorf("%T added %s to a text item", item, key)
			}
		}
	}
	requireJSONEqual(t, mediaJSON(t, stable.ToParam()), []byte(text))
	requireJSONEqual(t, mediaJSON(t, beta.ToParam()), []byte(text))
}

func TestResponseMediaFileCompatibility(t *testing.T) {
	const audio = `{"type":"input_audio","file_id":"file-audio"}`
	stable := decodeComparableMedia[responses.ResponseInputContentUnion](t, audio)
	beta := decodeComparableMedia[openai.BetaResponseInputContentUnion](t, audio)
	if stable.Format != nil || beta.Format != nil || stable.JSON.Format.Valid() || beta.JSON.Format.Valid() {
		t.Fatal("audio without a format gained a format")
	}
	if stable.FileID != "file-audio" || beta.FileID != "file-audio" {
		t.Fatal("lost the audio file ID")
	}
	requireJSONEqual(t, mediaJSON(t, stable.ToParam()), []byte(audio))
	requireJSONEqual(t, mediaJSON(t, beta.ToParam()), []byte(audio))
}

func TestResponseMediaTypedFormatCompatibility(t *testing.T) {
	const format = `{"type":"audio/pcm","sample_rate":24000,"future_codec":"pcm16"}`
	const audio = `{"type":"input_audio","audio_url":"data:audio/pcm;base64,AQID","format":` + format + `}`
	stable := decodeComparableMedia[responses.ResponseInputContentUnion](t, audio)
	beta := decodeComparableMedia[openai.BetaResponseInputContentUnion](t, audio)
	if stable.Format == nil || beta.Format == nil || !stable.JSON.Format.Valid() || !beta.JSON.Format.Valid() {
		t.Fatal("missing audio format or presence metadata")
	}
	if stable.Format.RawJSON() != format || beta.Format.RawJSON() != format ||
		stable.AsInputAudio().Format.JSON.ExtraFields["future_codec"].Raw() != `"pcm16"` ||
		beta.AsInputAudio().Format.JSON.ExtraFields["future_codec"].Raw() != `"pcm16"` {
		t.Fatal("lost the original format or unknown-field metadata")
	}
	for _, item := range []any{stable, beta} {
		var decoded struct {
			Format struct {
				Type       string `json:"type"`
				SampleRate int    `json:"sample_rate"`
			} `json:"format"`
		}
		if err := json.Unmarshal(mediaJSON(t, item), &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.Format.Type != "audio/pcm" || decoded.Format.SampleRate != 24000 {
			t.Errorf("%T lost its audio format", item)
		}
	}
	for _, param := range []any{stable.ToParam(), beta.ToParam(), stable.AsInputAudio().ToParam(), beta.AsInputAudio().ToParam()} {
		requireJSONEqual(t, mediaJSON(t, param), []byte(audio))
	}
}

func requireMediaBuffer[T interface{ GetBufferID() *string }](t *testing.T, parts []T) {
	t.Helper()
	if len(parts) != 1 {
		t.Fatalf("got %d content parts, want one buffer reference", len(parts))
	}
	if id := parts[0].GetBufferID(); id == nil || *id != "mic" {
		t.Error("missing typed WebSocket buffer ID")
	}
}

func TestResponseMediaWebSocketInputCompatibility(t *testing.T) {
	const input = `[{"role":"user","content":[{"type":"content_part_buffer_reference","buffer_id":"mic"}]}]`
	const tagged = `[{"type":"message","role":"user","content":[{"type":"content_part_buffer_reference","buffer_id":"mic"}]}]`
	for name, raw := range map[string]string{"untagged": input, "tagged": tagged} {
		t.Run(name, func(t *testing.T) {
			stable := decodeComparableMedia[responses.ResponsesClientEventResponseCreateInputUnionParam](t, raw)
			beta := decodeComparableMedia[openai.BetaResponsesClientEventResponseCreateInputUnionParam](t, raw)
			requireJSONEqual(t, mediaJSON(t, stable), []byte(raw))
			requireJSONEqual(t, mediaJSON(t, beta), []byte(raw))
			if items := stable.OfWebSocketInputItemList; items == nil || len(*items) != 1 || (*items)[0].OfUser == nil {
				t.Error("missing typed stable WebSocket input")
			} else {
				requireMediaBuffer(t, (*items)[0].OfUser.Content.OfContentParts)
			}
			if items := beta.OfWebSocketInputItemList; items == nil || len(*items) != 1 || (*items)[0].OfUser == nil {
				t.Error("missing typed beta WebSocket input")
			} else {
				requireMediaBuffer(t, (*items)[0].OfUser.Content.OfContentParts)
			}
		})
	}

	var items responses.WebSocketInputItemListParam
	var betaItems openai.BetaWebSocketInputItemListParam
	for _, raw := range []string{input, "null", "[]"} {
		if err := json.Unmarshal([]byte(raw), &items); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(raw), &betaItems); err != nil {
			t.Fatal(err)
		}
		for _, v := range []any{
			responses.ResponsesClientEventResponseCreateInputUnionParam{OfWebSocketInputItemList: &items},
			openai.BetaResponsesClientEventResponseCreateInputUnionParam{OfWebSocketInputItemList: &betaItems},
		} {
			requireJSONEqual(t, mediaJSON(t, v), []byte(raw))
		}
	}
}

func TestConversationsRejectConfigurationUpdates(t *testing.T) {
	var item responses.ResponseInputItemUnionParam
	raw := `{"type":"configuration_update","reasoning":{"experimental":{"persistent":{"deadline":"24h"}}}}`
	if err := json.Unmarshal([]byte(raw), &item); err != nil || item.OfConfigurationUpdate == nil {
		t.Fatalf("decode configuration update: %v", err)
	}
	items := []responses.ResponseInputItemUnionParam{item}
	input := responses.ResponseNewParamsInputUnion{OfInputItemList: items}
	if data, err := json.Marshal(input); err != nil || !strings.Contains(string(data), "configuration_update") {
		t.Fatalf("Responses rejected configuration update: %s, %v", data, err)
	}
	for _, body := range []any{
		conversations.ConversationNewParams{Items: items},
		conversations.ItemNewParams{Items: items},
	} {
		if _, err := json.Marshal(body); err == nil || !strings.Contains(err.Error(), "configuration_update") {
			t.Errorf("%T should reject configuration_update, got %v", body, err)
		}
	}
}

func TestConversationsExcludeResponsesTimingItems(t *testing.T) {
	// Existing callers can still pass the same slices to both endpoints.
	var create []responses.ResponseInputItemUnionParam = conversations.ConversationNewParams{}.Items
	var appendItems []responses.ResponseInputItemUnionParam = conversations.ItemNewParams{}.Items
	for _, name := range []string{"OfClockCall", "OfClockCallOutput", "OfCurrentTimeReminder", "OfReasoningDeadline"} {
		for _, items := range []any{create, appendItems} {
			if _, ok := reflect.TypeOf(items).Elem().FieldByName(name); ok {
				t.Errorf("Conversations accepts %s", name)
			}
		}
		for _, item := range []any{responses.ResponseMediaInputItemUnionParam{}, responses.ResponseWebsocketInputItemUnionParam{}, responses.ResponseReplayInputItemUnionParam{}} {
			if _, ok := reflect.TypeOf(item).FieldByName(name); !ok {
				t.Errorf("%T is missing %s", item, name)
			}
		}
	}
	replay := responses.ResponseNewParamsInputUnion{
		OfMediaInputItemList: []responses.ResponseMediaInputItemUnionParam{
			responses.ResponseMediaInputItemParamOfClockCall("call_1", "cc_1"),
			responses.ResponseMediaInputItemParamOfClockCallOutput("call_1", "cco_1", "2026-12-09T00:00:00Z"),
			responses.ResponseMediaInputItemParamOfCurrentTimeReminder("2026-12-09T00:00:00Z", "ctr_1"),
			responses.ResponseMediaInputItemParamOfReasoningDeadline("2026-12-09T00:00:00Z", "rd_1", "activated"),
		},
	}
	raw, err := json.Marshal(replay)
	if err != nil {
		t.Fatal(err)
	}
	var got []struct{ Type string }
	if err := json.Unmarshal(raw, &got); err != nil || len(got) != 4 {
		t.Fatalf("invalid Responses input %s: %v", raw, err)
	}
	for i, want := range []string{"clock_call", "clock_call_output", "current_time_reminder", "reasoning_deadline"} {
		if got[i].Type != want {
			t.Errorf("item %d: got %q, want %q", i, got[i].Type, want)
		}
	}
	var decoded responses.ResponseNewParamsInputUnion
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	items := decoded.OfMediaInputItemList
	if len(items) != 4 || items[0].OfClockCall == nil || items[1].OfClockCallOutput == nil ||
		items[2].OfCurrentTimeReminder == nil || items[3].OfReasoningDeadline == nil {
		t.Fatal("expected typed timing items in the Responses replay list")
	}
	requireJSONEqual(t, mediaJSON(t, decoded), raw)
}

// Existing callers can use either public name for the auto container policy.
// Check both assignments here too, since the consumer suite is a separate module.
var (
	_ = responses.ToolCodeInterpreterContainerCodeInterpreterContainerAutoParam{
		NetworkPolicy: responses.ToolCodeInterpreterContainerCodeInterpreterToolAutoNetworkPolicyUnionParam{},
	}
	_ responses.ResponseToolSearchOutputItemParamToolCodeInterpreterContainerCodeInterpreterToolAutoNetworkPolicyUnion = responses.ToolCodeInterpreterContainerCodeInterpreterContainerAutoParam{}.NetworkPolicy
)

func TestCodeInterpreterContainerAcrossRequestTools(t *testing.T) {
	container := responses.ToolCodeInterpreterContainerCodeInterpreterContainerAutoParam{
		NetworkPolicy: responses.ToolCodeInterpreterContainerCodeInterpreterToolAutoNetworkPolicyUnionParam{
			OfDisabled: &responses.ContainerNetworkPolicyDisabledParam{},
		},
	}
	tools := []responses.ToolUnionParam{responses.ToolParamOfCodeInterpreter(container)}
	create, err := json.Marshal(responses.ResponseNewParams{Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	compact, err := json.Marshal(responses.ResponseCompactParams{Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range [][]byte{create, compact} {
		var body struct{ Tools json.RawMessage }
		if err := json.Unmarshal(raw, &body); err != nil || !strings.Contains(string(body.Tools), `"network_policy":{"type":"disabled"}`) {
			t.Fatalf("Code Interpreter request lost its policy: %s %v", raw, err)
		}
	}
}

func TestResponseToolScopes(t *testing.T) {
	for _, request := range []any{
		responses.ResponseCompactParams{Tools: []responses.ToolUnionParam{
			{OfVideoRead: &responses.ResponseVideoReadToolParam{Execution: "client"}},
		}},
		openai.BetaResponseCompactParams{Tools: []openai.BetaToolUnionParam{
			{OfVideoRead: &openai.BetaResponseVideoReadToolParam{Execution: "client"}},
		}},
	} {
		raw, err := json.Marshal(request)
		if err != nil || !strings.Contains(string(raw), `"type":"video_read"`) {
			t.Fatalf("video tool missing from compact: %s %v", raw, err)
		}
	}
	for _, tools := range []any{
		responses.ResponseToolSearchOutputItemParam{}.Tools,
		openai.BetaResponseToolSearchOutputItemParam{}.Tools,
	} {
		element := reflect.TypeOf(tools).Elem()
		if _, ok := element.FieldByName("OfVideoRead"); ok {
			t.Errorf("%s exposes video_read", element)
		}
		if _, ok := element.FieldByName("OfClock"); ok {
			t.Errorf("%s exposes clock", element)
		}
	}

	for _, beta := range []bool{false, true} {
		for _, video := range []bool{false, true} {
			var create, extra, count any
			if beta {
				tools := []openai.BetaToolUnionParam{{OfClock: &openai.BetaClockToolParam{}}}
				if video {
					tools[0] = openai.BetaToolUnionParam{OfVideoRead: &openai.BetaResponseVideoReadToolParam{Execution: "client"}}
				}
				create = openai.BetaResponseNewParams{Tools: tools}
				extra = openai.BetaResponseInputItemAdditionalToolsParam{Tools: tools}
				count = openai.BetaResponseInputTokenCountParams{Tools: tools}
			} else {
				tools := []responses.ToolUnionParam{{OfClock: &responses.ClockToolParam{}}}
				if video {
					tools[0] = responses.ToolUnionParam{OfVideoRead: &responses.ResponseVideoReadToolParam{Execution: "client"}}
				}
				create = responses.ResponseNewParams{Tools: tools}
				extra = responses.ResponseInputItemAdditionalToolsParam{Tools: tools}
				count = responses.InputTokenCountParams{Tools: tools}
			}
			if _, err := json.Marshal(create); err != nil {
				t.Errorf("%T: %v", create, err)
			}
			if _, err := json.Marshal(extra); err == nil {
				t.Errorf("%T accepted a restricted tool (video=%t)", extra, video)
			}
			if _, err := json.Marshal(count); (err != nil) != video {
				t.Errorf("%T unexpected result (video=%t): %v", count, video, err)
			}
		}
	}
}
