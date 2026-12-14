package openai_test

import (
	"encoding/json"
	"math"
	"slices"
	"testing"

	openai "github.com/openai/openai-go/v4"
)

func TestEmbeddingFloat32(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want []float32
	}{
		{`[0.1,-0.25,1.0000000298023224]`, []float32{0.1, -0.25, 1}},
		{`[]`, []float32{}},
		{`"AAAAPwAAgL4="`, nil},
		{`""`, nil},
		{`null`, nil},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			var e openai.Embedding
			if err := json.Unmarshal([]byte(`{"embedding":`+tc.raw+`}`), &e); err != nil {
				t.Fatal(err)
			}
			got, err := e.Float32()
			if (err != nil) != (tc.want == nil) || (got == nil) != (tc.want == nil) || !slices.Equal(got, tc.want) {
				t.Fatalf("Float32() = (%#v, %v), want %#v with an error only for nil", got, err, tc.want)
			}
		})
	}
}

func TestEmbeddingFloat32InvalidValue(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64, -math.MaxFloat64} {
		var e openai.Embedding
		e.Embedding.OfFloatArray = []float64{1, value}
		if got, err := e.Float32(); err == nil || got != nil {
			t.Errorf("Float32() for %v = (%v, %v), want nil and an error", value, got, err)
		}
	}
}
