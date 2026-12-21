package apijson_test

import (
	"encoding/json"
	"testing"

	"github.com/openai/openai-go/v4/responses"
)

func TestResponseMetadataPaths(t *testing.T) {
	const raw = `{"delta":"one","delta":"two","content_index":0,"output_index":null,"sequence_number":{},"future":[42]}`
	var first, second responses.ResponseTextDeltaEvent
	if err := json.Unmarshal([]byte(raw), &first); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"delta":"other","output_index":1}`), &second); err != nil {
		t.Fatal(err)
	}
	m := first.JSON
	if first.RawJSON() != raw || first.Delta != "one" || m.Delta.Raw() != `"one"` || !m.Delta.Valid() ||
		!m.ContentIndex.Valid() || m.ContentIndex.Raw() != "0" || m.OutputIndex.Valid() || m.OutputIndex.Raw() != "null" ||
		m.SequenceNumber.Valid() || m.SequenceNumber.Raw() != "{}" || m.ItemID.Raw() != "" || m.ExtraFields["future"].Raw() != "[42]" {
		t.Fatal("incorrect raw, duplicate, zero, null, invalid, omitted or unknown field metadata")
	}
	if second.JSON.Delta.Raw() != `"other"` || !second.JSON.OutputIndex.Valid() || second.JSON.ExtraFields != nil {
		t.Fatal("metadata leaked between destinations")
	}
}

func TestResponseMetadataAllocations(t *testing.T) {
	// Null fields isolate metadata writes from primitive decoding. Both objects
	// fit in the same small map, so adding fields should not allocate per write.
	allocations := func(raw string) float64 {
		data := []byte(raw)
		return testing.AllocsPerRun(20, func() {
			var event responses.ResponseTextDeltaEvent
			if err := json.Unmarshal(data, &event); err != nil {
				t.Fatal(err)
			}
		})
	}
	one := allocations(`{"delta":null}`)
	many := allocations(`{"delta":null,"item_id":null,"output_index":null,"content_index":null,"sequence_number":null,"type":null,"logprobs":null}`)
	if many-one > 2 {
		t.Fatalf("six more null fields added %.0f allocations", many-one)
	}
}

func BenchmarkResponseMetadata(b *testing.B) {
	data := []byte(`{"type":"response.output_text.delta","item_id":"msg_1","output_index":0,"content_index":0,"delta":" hi","logprobs":[],"sequence_number":1}`)
	b.ReportAllocs()
	for b.Loop() {
		var v responses.ResponseStreamEventUnion
		if err := json.Unmarshal(data, &v); err != nil {
			b.Fatal(err)
		}
	}
}
