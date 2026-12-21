package ssestream_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4/packages/ssestream"
	"github.com/openai/openai-go/v4/responses"
)

const textDelta = `data: {"type":"response.output_text.delta","item_id":"msg_1","output_index":0,"content_index":0,"delta":" hi","logprobs":[],"sequence_number":1}` + "\n\n"

func eventStream[T any](input string) *ssestream.Stream[T] {
	decoder := ssestream.NewDecoder(&http.Response{Body: io.NopCloser(strings.NewReader(input))})
	return ssestream.NewStream[T](decoder, nil)
}

func TestResponseStreamSnapshots(t *testing.T) {
	const first = `{"type":"response.completed","response":{"id":"resp_1","future":42,"output":[{"type":"message","content":[{"type":"output_text","text":"one"}]}]}}`
	const last = `{"type":"response.queued","sequence_number":2}`
	s := eventStream[responses.ResponseStreamEventUnion]("data: " + first + "\n\n" + textDelta + "data: " + last + "\n\ndata: {broken\n\n")
	defer func() { _ = s.Close() }()
	if !s.Next() {
		t.Fatal("missing completed event")
	}
	saved := s.Current()
	if !s.Next() {
		t.Fatal("missing delta")
	}
	delta := s.Current()
	if delta.Response.ID != "" || delta.JSON.Response.Raw() != "" || delta.Delta != " hi" {
		t.Fatal("completed response leaked into delta")
	}
	if !s.Next() {
		t.Fatal("missing queued event")
	}
	if current := s.Current(); current.Delta != "" || current.JSON.Delta.Raw() != "" || current.RawJSON() != last {
		t.Fatal("delta leaked into queued event")
	}
	if s.Next() || s.Err() == nil || s.Current().RawJSON() != last {
		t.Fatal("failed event replaced last successful event")
	}
	if saved.RawJSON() != first || saved.Response.OutputText() != "one" || saved.Response.JSON.ExtraFields["future"].Raw() != "42" || delta.JSON.Delta.Raw() != `" hi"` {
		t.Fatal("saved event changed")
	}
}

// This custom unmarshaler intentionally retains its receiver.
type retainingEvent struct {
	responses.ResponseStreamEventUnion
	receiver *retainingEvent
}

func (e *retainingEvent) UnmarshalJSON(data []byte) error {
	e.receiver = e
	return e.ResponseStreamEventUnion.UnmarshalJSON(data)
}

func TestCustomStreamReceiverLifetime(t *testing.T) {
	s := eventStream[retainingEvent](textDelta + textDelta)
	defer func() { _ = s.Close() }()
	if !s.Next() {
		t.Fatal("missing first event")
	}
	first := s.Current().receiver
	if !s.Next() || first == nil || first == s.Current().receiver || first.Delta != " hi" {
		t.Fatal("custom receiver reused or cleared")
	}
}

func streamAllocations[T any](t *testing.T, input string) float64 {
	t.Helper()
	return testing.AllocsPerRun(10, func() {
		s := eventStream[T](input)
		n := 0
		for s.Next() {
			n++
		}
		if s.Err() != nil || n != 32 {
			t.Fatalf("decoded %d events", n)
		}
	})
}

func TestResponseStreamAllocations(t *testing.T) {
	input := strings.Repeat(textDelta, 32)
	fresh := streamAllocations[retainingEvent](t, input)
	reused := streamAllocations[responses.ResponseStreamEventUnion](t, input)
	// Both decode the same SDK type. Reuse should save almost one allocation per event.
	if fresh-reused < 24 {
		t.Fatalf("saved only %.0f allocations over 32 events", fresh-reused)
	}
}

func BenchmarkResponseStreamDecode(b *testing.B) {
	for _, count := range []int{1, 100} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			input := strings.Repeat(textDelta, count)
			b.ReportAllocs()
			for b.Loop() {
				s := eventStream[responses.ResponseStreamEventUnion](input)
				n := 0
				for s.Next() {
					n += len(s.Current().Delta)
				}
				if s.Err() != nil || n != count*3 {
					b.Fatal("incorrect stream")
				}
			}
		})
	}
}
