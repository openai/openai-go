package responses_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4/responses"
)

func textResponse(count int) responses.Response {
	var r responses.Response
	for range count {
		r.Output = append(r.Output, responses.ResponseOutputItemUnion{
			Type: "message",
			Content: []responses.ResponseOutputMessageContentUnion{
				{Type: "output_text", Text: strings.Repeat("x", 1024)},
			},
		})
	}
	return r
}

func TestOutputTextAllocations(t *testing.T) {
	r := textResponse(64)
	if n := testing.AllocsPerRun(20, func() {
		if len(r.OutputText()) != 64*1024 {
			t.Fatal("incomplete output")
		}
	}); n > 1 {
		t.Fatalf("OutputText allocated %.0f times for 64 parts, want at most one buffer", n)
	}
}

func BenchmarkResponseOutputText(b *testing.B) {
	for _, count := range []int{1, 2, 64} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			r := textResponse(count)
			b.ReportAllocs()
			for b.Loop() {
				if len(r.OutputText()) != count*1024 {
					b.Fatal("incomplete output")
				}
			}
		})
	}
}
