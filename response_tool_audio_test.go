package openai_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/responses"
)

func TestToolAudioComparableProjections(t *testing.T) {
	for _, raw := range []string{
		`{"type":"input_text","text":"unchanged"}`,
		`{"type":"input_audio","file_id":"file-a","format":{"type":"audio/wav"}}`,
	} {
		items := []any{
			decodeComparableMedia[responses.ResponseFunctionCallOutputItemUnion](t, raw),
			decodeComparableMedia[responses.ResponseFunctionToolCallOutputItemOutputOutputContentListItemUnion](t, raw),
			decodeComparableMedia[responses.ResponseCustomToolCallOutputOutputOutputContentListItemUnion](t, raw),
			decodeComparableMedia[openai.BetaResponseFunctionCallOutputItemUnion](t, raw),
			decodeComparableMedia[openai.BetaResponseFunctionToolCallOutputItemOutputOutputContentListItemUnion](t, raw),
			decodeComparableMedia[openai.BetaResponseCustomToolCallOutputOutputOutputContentListItemUnion](t, raw),
		}
		for _, item := range items {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(mediaJSON(t, item), &fields); err != nil {
				t.Fatal(err)
			}
			if fields["audio_url"] != nil || (fields["format"] != nil) != strings.Contains(raw, "format") {
				t.Errorf("unexpected audio projection for %T", item)
			}
		}
	}
}

func TestToolAudioToParam(t *testing.T) {
	for _, raw := range []string{
		`{"type":"input_audio","file_id":"file-a","prompt_cache_breakpoint":null}`,
		`{"type":"input_audio","audio_url":"data:audio/wav;base64,AQID","format":{"type":"audio/wav"}}`,
		`{"type":"input_audio","file_id":"file-a","prompt_cache_breakpoint":{"mode":"explicit","ttl":"30m"}}`,
	} {
		stable := decodeComparableMedia[responses.ResponseFunctionToolCallOutputItemOutputOutputContentListItemUnion](t, raw)
		beta := decodeComparableMedia[openai.BetaResponseCustomToolCallOutputOutputOutputContentListItemUnion](t, raw)
		requireJSONEqual(t, mediaJSON(t, stable.AsInputAudio().ToParam()), []byte(raw))
		requireJSONEqual(t, mediaJSON(t, beta.AsInputAudio().ToParam()), []byte(raw))
	}
}

func TestToolAudioResponsesReplay(t *testing.T) {
	file := responses.ResponseToolAudioParam{FileID: openai.String("file-voicemail")}
	inline := responses.ResponseToolAudioParam{AudioURL: openai.String("data:audio/wav;base64,AQID")}
	text := &responses.ResponseInputTextContentParam{Text: "Recording"}
	fn := responses.ResponseInputItemParamOfFunctionCallOutput(responses.ResponseFunctionCallOutputItemListParam{
		{OfInputText: text}, {OfInputAudio: &file}, {OfInputAudio: &inline},
	})
	fn.OfFunctionCallOutput.CallID = openai.String("call")
	custom := responses.ResponseInputItemParamOfCustomToolCallOutput("call", []responses.ResponseCustomToolCallOutputOutputOutputContentListItemUnionParam{
		{OfInputText: &responses.ResponseInputTextParam{Text: "Recording"}}, {OfInputAudio: &file}, {OfInputAudio: &inline},
	})
	for _, item := range []responses.ResponseInputItemUnionParam{fn, custom} {
		var decoded responses.ResponseInputItemUnionParam
		if err := json.Unmarshal(mediaJSON(t, item), &decoded); err != nil {
			t.Fatal(err)
		}
		for _, current := range []responses.ResponseInputItemUnionParam{item, decoded} {
			items := responses.ResponseInputParam{{OfItemReference: &responses.ResponseInputItemItemReferenceParam{ID: "msg_1"}}, current}
			for _, request := range []any{
				responses.ResponseNewParams{Input: responses.ResponseNewParamsInputUnion{OfInputItemList: items}},
				responses.ResponseCompactParams{Input: responses.ResponseCompactParamsInputUnion{OfResponseInputItemArray: items}},
			} {
				var body struct {
					Input []struct {
						Output json.RawMessage `json:"output"`
					} `json:"input"`
				}
				if err := json.Unmarshal(mediaJSON(t, request), &body); err != nil {
					t.Fatal(err)
				}
				if len(body.Input) != 2 {
					t.Fatalf("%T serialized %d items, want 2", request, len(body.Input))
				}
				requireJSONEqual(t, body.Input[1].Output, []byte(`[{"type":"input_text","text":"Recording"},{"type":"input_audio","file_id":"file-voicemail"},{"type":"input_audio","audio_url":"data:audio/wav;base64,AQID"}]`))
			}
		}
	}
}
