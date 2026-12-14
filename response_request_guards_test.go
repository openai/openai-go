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

func checkRequestTag(t *testing.T, request any, tag string, allowed bool) {
	t.Helper()
	data, err := json.Marshal(request)
	if allowed {
		if err != nil || !strings.Contains(string(data), `"type":"`+tag+`"`) {
			t.Errorf("%T lost %s: %s, %v", request, tag, data, err)
		}
	} else if err == nil || !strings.Contains(err.Error(), tag) {
		t.Errorf("%T should reject %s, got %v", request, tag, err)
	}
}

func TestConvertedToolScopes(t *testing.T) {
	for _, kind := range []string{"clock", "video_read"} {
		raw := []byte(`{"type":"clock"}`)
		if kind == "video_read" {
			raw = []byte(`{"type":"video_read","execution":"client"}`)
		}
		var tool responses.ToolUnion
		var beta openai.BetaToolUnion
		for _, target := range []any{&tool, &beta} {
			if err := json.Unmarshal(raw, target); err != nil {
				t.Fatal(err)
			}
		}
		tools := []responses.ToolUnionParam{tool.ToParam()}
		betaTools := []openai.BetaToolUnionParam{beta.ToParam()}
		for _, request := range []any{
			responses.ResponseNewParams{Tools: tools}, openai.BetaResponseNewParams{Tools: betaTools},
			responses.ResponseCompactParams{Tools: tools}, openai.BetaResponseCompactParams{Tools: betaTools},
		} {
			checkRequestTag(t, request, kind, true)
		}
		checkRequestTag(t, responses.InputTokenCountParams{Tools: tools}, kind, kind == "clock")
		checkRequestTag(t, openai.BetaResponseInputTokenCountParams{Tools: betaTools}, kind, kind == "clock")
		checkRequestTag(t, responses.ResponseInputItemAdditionalToolsParam{Tools: tools}, kind, false)
		checkRequestTag(t, openai.BetaResponseInputItemAdditionalToolsParam{Tools: betaTools}, kind, false)
	}
}

func TestConversationsRejectFreshAudio(t *testing.T) {
	content := responses.ResponseInputMessageContentListParam{
		{OfInputAudio: &responses.ResponseReturnedInputAudioParam{FileID: openai.String("file-audio")}},
	}
	for name, message := range map[string]responses.ResponseInputItemUnionParam{
		"OfInputMessage": responses.ResponseInputItemParamOfInputMessage(content, "user"),
		"OfMessage":      responses.ResponseInputItemParamOfMessage(content, "user"),
	} {
		t.Run(name, func(t *testing.T) {
			items := []responses.ResponseInputItemUnionParam{message}
			checkRequestTag(t, conversations.ConversationNewParams{Items: items}, "input_audio", false)
			checkRequestTag(t, conversations.ItemNewParams{Items: items}, "input_audio", false)
			checkRequestTag(t, responses.ResponseNewParams{Input: responses.ResponseNewParamsInputUnion{OfInputItemList: items}}, "input_audio", true)
		})
	}
	stored := []responses.ResponseInputItemUnionParam{
		{OfItemReference: &responses.ResponseInputItemItemReferenceParam{Type: "item_reference", ID: "msg_audio"}},
	}
	for _, request := range []any{conversations.ConversationNewParams{Items: stored}, conversations.ItemNewParams{Items: stored}} {
		requireJSONEqual(t, mediaJSON(t, request), []byte(`{"items":[{"type":"item_reference","id":"msg_audio"}]}`))
	}
}

func TestConvertedHistoryScopes(t *testing.T) {
	for tag, raw := range map[string]string{
		"configuration_update":   `{"type":"configuration_update","reasoning":{"experimental":{"persistent":{"deadline":"24h"}}}}`,
		"clock_call":             `{"type":"clock_call","call_id":"call_1","id":"cc_1"}`,
		"video_read_call_output": `{"type":"video_read_call_output","call_id":"call_1","execution":"client","status":"completed","output":"unavailable"}`,
		"input_video_reference":  `{"role":"user","content":[{"type":"input_video_reference","execution":"client","video_id":"clip"}]}`,
		"input_audio":            `{"role":"user","content":[{"type":"input_audio","audio_url":"data:audio/wav;base64,AQID"}]}`,
		"input_text":             `{"role":"user","content":[{"type":"input_text","text":"input_video_reference"}]}`,
	} {
		var item responses.ResponseInputItemUnion
		var beta openai.BetaResponseInputItemUnion
		for _, target := range []any{&item, &beta} {
			if err := json.Unmarshal([]byte(raw), target); err != nil {
				t.Fatal(err)
			}
		}
		checkReplayScope(t, tag, item.ToParam(), beta.ToParam())
	}
	part := responses.ResponseInputContentParamOfInputVideoReference("client")
	part.OfInputVideoReference.VideoID = openai.String("clip")
	betaPart := openai.BetaResponseInputContentParamOfInputVideoReference("client")
	betaPart.OfInputVideoReference.VideoID = openai.String("clip")
	checkReplayScope(t, "input_video_reference",
		responses.ResponseInputItemParamOfInputMessage(responses.ResponseInputMessageContentListParam{part}, "user"),
		openai.BetaResponseInputItemParamOfInputMessage(openai.BetaResponseInputMessageContentListParam{betaPart}, "user"))
}

func checkReplayScope(t *testing.T, tag string, item responses.ResponseInputItemUnionParam, beta openai.BetaResponseInputItemUnionParam) {
	t.Helper()
	items := []responses.ResponseInputItemUnionParam{item}
	betaItems := []openai.BetaResponseInputItemUnionParam{beta}
	for _, request := range []any{
		conversations.ConversationNewParams{Items: items}, conversations.ItemNewParams{Items: items},
	} {
		checkRequestTag(t, request, tag, tag == "input_text")
	}
	for _, request := range []any{
		responses.InputTokenCountParams{Input: responses.InputTokenCountParamsInputUnion{OfResponseInputItemArray: items}},
		responses.InputTokenCountParams{Input: responses.InputTokenCountParamsInputUnion{OfReplayItemList: []responses.ResponseReplayInputItemUnionParam{{OfResponseInputItemUnion: &item}}}},
		openai.BetaResponseInputTokenCountParams{Input: openai.BetaResponseInputTokenCountParamsInputUnion{OfBetaResponseInputItemArray: betaItems}},
	} {
		checkRequestTag(t, request, tag, tag != "input_video_reference" && tag != "video_read_call_output")
	}
	for _, request := range []any{
		responses.ResponseNewParams{Input: responses.ResponseNewParamsInputUnion{OfInputItemList: items}},
		responses.ResponseCompactParams{Input: responses.ResponseCompactParamsInputUnion{OfResponseInputItemArray: items}},
		openai.BetaResponseNewParams{Input: openai.BetaResponseNewParamsInputUnion{OfInputItemList: betaItems}},
		openai.BetaResponseCompactParams{Input: openai.BetaResponseCompactParamsInputUnion{OfBetaResponseInputItemArray: betaItems}},
	} {
		checkRequestTag(t, request, tag, true)
	}
}

// The wire schema also uses InputItem for returned instructions. Its response
// accessors must stay independent of the narrower Conversations parameter.
func TestReturnedTimingItems(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want any
	}{
		{`{"type":"clock_call","id":"cc_1","call_id":"call_1"}`, responses.ResponseClockCall{}},
		{`{"type":"clock_call_output","id":"co_1","call_id":"call_1","output":"2026-12-09T00:00:00Z"}`, responses.ResponseClockCallOutput{}},
		{`{"type":"current_time_reminder","id":"ctr_1","current_time":"2026-12-09T00:00:00Z"}`, responses.ResponseCurrentTimeReminder{}},
		{`{"type":"reasoning_deadline","id":"rd_1","deadline":"2026-12-09T00:00:00Z","reason":"activated"}`, responses.ResponseReasoningDeadline{}},
	} {
		var input responses.ResponseItemUnion
		var output responses.ResponseOutputItemUnion
		for _, target := range []any{&input, &output} {
			if err := json.Unmarshal([]byte(tc.raw), target); err != nil {
				t.Fatal(err)
			}
		}
		var response responses.Response
		if err := json.Unmarshal([]byte(`{"instructions":[`+tc.raw+`]}`), &response); err != nil {
			t.Fatal(err)
		}
		instructions := response.Instructions.AsInputItemList()
		if len(instructions) != 1 {
			t.Fatalf("lost instruction %s", tc.raw)
		}
		for _, got := range []any{instructions[0].AsAny(), input.AsAny(), output.AsAny()} {
			if reflect.TypeOf(got) != reflect.TypeOf(tc.want) {
				t.Fatalf("got %T, want %T", got, tc.want)
			}
			checkRequestTag(t, got, input.Type, true)
		}
	}
}
