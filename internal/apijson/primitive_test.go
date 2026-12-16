package apijson_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
)

func textOffsets(n int) []byte {
	return []byte(`{"text_offset":[` + strings.Repeat("1024,", n-1) + `2048]}`)
}

func TestPrimitiveArrayAllocations(t *testing.T) {
	// Allow for slice growth, but not an allocation per primitive. Use offsets
	// outside the runtime's small integer cache and a fresh destination each time.
	allocations := func(n int) float64 {
		data := textOffsets(n)
		return testing.AllocsPerRun(10, func() {
			var p openai.CompletionChoiceLogprobs
			if err := json.Unmarshal(data, &p); err != nil {
				t.Fatal(err)
			}
			if !p.JSON.TextOffset.Valid() || len(p.TextOffset) != n || p.TextOffset[n-1] != 2048 {
				t.Fatal("incorrect text offsets")
			}
		})
	}
	if growth := allocations(256) - allocations(1); growth > 64 {
		t.Fatalf("255 more offsets added %.0f allocations", growth)
	}
}

func BenchmarkPrimitiveTextOffsets(b *testing.B) {
	data := textOffsets(256)
	b.ReportAllocs()
	for b.Loop() {
		var p openai.CompletionChoiceLogprobs
		if err := json.Unmarshal(data, &p); err != nil {
			b.Fatal(err)
		}
	}
}
