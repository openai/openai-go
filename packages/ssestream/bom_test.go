package ssestream

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestDecoderBOM(t *testing.T) {
	const bom = "\uFEFF"
	for _, tc := range []struct {
		name string
		body string
		want []string
	}{
		{"fragmented prefix", bom + "data: first\n\ndata: [DONE]\n\n", []string{"first\n", "[DONE]\n"}},
		{"only one prefix", bom + bom + "data: ignored\n\ndata: ok\n\n", []string{"ok\n"}},
		{"after blank line", "\n" + bom + "data: ignored\n\n", nil},
		{"later event", "data: first\n\n" + bom + "data: ignored\n\n", []string{"first\n"}},
		{"payload", "data: " + bom + "value\n\n", []string{bom + "value\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := iotest.OneByteReader(strings.NewReader(tc.body))
			dec := NewDecoder(&http.Response{Body: io.NopCloser(body)})
			var got []string
			for dec.Next() {
				got = append(got, string(dec.Event().Data))
			}
			if err := dec.Err(); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
