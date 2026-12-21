package apijson_test

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
)

func TestEmbeddingFloatArray(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want []float64
	}{
		{"[]", []float64{}},
		{"[  ]", []float64{}},
		{"[ 1, -0, -2.5e-3, 5e-324 ]", []float64{1, math.Copysign(0, -1), -0.0025, math.SmallestNonzeroFloat64}},
		{"[1,null]", nil},
		{"[1,true]", nil},
		{`[1,"2,3"]`, nil},
		{"[1,[2,3]]", nil},
		{"[1,{}]", nil},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			var u openai.EmbeddingEmbeddingUnion
			if err := json.Unmarshal([]byte(tc.raw), &u); err != nil {
				t.Fatal(err)
			}
			if u.RawJSON() != tc.raw || u.JSON.OfFloatArray.Valid() != (tc.want != nil) || (u.OfFloatArray == nil) != (tc.want == nil) || !slices.EqualFunc(u.OfFloatArray, tc.want, func(a, b float64) bool { return math.Float64bits(a) == math.Float64bits(b) }) {
				t.Fatalf("unexpected embedding %v, valid %t", u.OfFloatArray, u.JSON.OfFloatArray.Valid())
			}
		})
	}
	// The loose conversion helper must still accept non-numeric elements.
	var u openai.EmbeddingEmbeddingUnion
	if err := json.Unmarshal([]byte(`[1,"2",true,null]`), &u); err != nil {
		t.Fatal(err)
	}
	if got := u.AsFloatArray(); !slices.Equal(got, []float64{1, 2, 1, 0}) {
		t.Fatalf("loose conversion = %v", got)
	}
	if err := json.Unmarshal([]byte("[1,2,]"), &u); err == nil {
		t.Fatal("accepted a trailing comma")
	}
}

func embeddingVector(n int) []byte {
	return []byte("[" + strings.Repeat("0.012345,-0.067891,1.5e-5,0.00123,", n/4-1) + "0.012345,-0.067891,1.5e-5,0.00123]")
}

func TestEmbeddingVectorAllocations(t *testing.T) {
	allocations := func(n int) float64 {
		data := embeddingVector(n)
		return testing.AllocsPerRun(10, func() {
			var u openai.EmbeddingEmbeddingUnion
			if err := json.Unmarshal(data, &u); err != nil {
				t.Fatal(err)
			}
			if len(u.OfFloatArray) != n {
				t.Fatalf("decoded %d values", len(u.OfFloatArray))
			}
		})
	}
	// A single destination allocation should suffice at both dimensions.
	if growth := allocations(1536) - allocations(4); growth > 6 {
		t.Fatalf("larger vector added %.0f allocations", growth)
	}
}

func BenchmarkEmbeddingVector(b *testing.B) {
	data := embeddingVector(1536)
	b.ReportAllocs()
	for b.Loop() {
		var u openai.EmbeddingEmbeddingUnion
		if err := json.Unmarshal(data, &u); err != nil {
			b.Fatal(err)
		}
	}
}
