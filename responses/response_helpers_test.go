package responses_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/openai/openai-go/v4/responses"
)

func TestResponseOutputTextAggregation(t *testing.T) {
	for _, test := range []struct {
		name   string
		output []responses.ResponseOutputItemUnion
		want   string
	}{
		{"nil output", nil, ""},
		{"empty output", []responses.ResponseOutputItemUnion{}, ""},
		{"nil and empty content", []responses.ResponseOutputItemUnion{{}, {Content: []responses.ResponseOutputMessageContentUnion{}}}, ""},
		{
			"single refusal with text",
			[]responses.ResponseOutputItemUnion{{Content: []responses.ResponseOutputMessageContentUnion{{Type: "refusal", Text: "ignored"}}}},
			"",
		},
		{
			"only output text in item and content order",
			[]responses.ResponseOutputItemUnion{
				{Type: "message", Content: []responses.ResponseOutputMessageContentUnion{
					{Type: "output_text", Text: "α\n"},
					{Type: "refusal", Refusal: "no", Text: "not copied"},
					{Type: "output_text", Text: ""},
					{Type: "future", Text: "not copied"},
					{Text: "not copied"},
					{Type: "output_text", Text: "β"},
				}},
				{},
				{Type: "message", Content: []responses.ResponseOutputMessageContentUnion{{Type: "output_text", Text: "!"}}},
			},
			"α\nβ!",
		},
		{
			"content on manually constructed item without message discriminator",
			[]responses.ResponseOutputItemUnion{{Content: []responses.ResponseOutputMessageContentUnion{{Type: "output_text", Text: "kept"}}}},
			"kept",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := responses.Response{Output: test.output}
			if got := response.OutputText(); got != test.want {
				t.Fatalf("OutputText() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestResponseOutputTextUsesCurrentFields(t *testing.T) {
	const body = `{"output":[{"type":"message","content":[{"type":"output_text","text":"original"},{"type":"output_text","text":"removed"}]}]}`
	var response responses.Response
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Output) != 1 || len(response.Output[0].Content) != 2 || response.RawJSON() != body {
		t.Fatal("fixture did not decode with response metadata")
	}
	response.Output[0].Content[0].Text = "edited"
	response.Output[0].Content[1].Type = "refusal"
	wantContent := append([]responses.ResponseOutputMessageContentUnion(nil), response.Output[0].Content...)
	for range 2 {
		if got := response.OutputText(); got != "edited" {
			t.Fatalf("OutputText() = %q, want current text field", got)
		}
	}
	if !reflect.DeepEqual(response.Output[0].Content, wantContent) || response.RawJSON() != body {
		t.Fatal("OutputText mutated the input or response metadata")
	}
}

func TestResponseOutputTextParts(t *testing.T) {
	var response responses.Response
	if got := response.OutputTextParts(); len(got) != 0 {
		t.Fatalf("empty response returned %d parts", len(got))
	}
	const body = `{"output":[
		{"type":"message","content":[
			{"type":"output_text","text":"🌍 café","annotations":[
				{"type":"url_citation","start_index":0,"end_index":1,"url":"https://example.com"},
				{"type":"file_citation","index":2,"file_id":"file_1"}]},
			{"type":"refusal","refusal":"no"},
			{"type":"output_text","text":" "}]},
		{"type":"message","content":[
			{"type":"output_text","text":"東京","annotations":[
				{"type":"url_citation","start_index":0,"end_index":2,"url":"https://example.org"}]}]}
	]}`
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	parts := response.OutputTextParts()
	if len(parts) != 3 || parts[0].Text != "🌍 café" || parts[1].Text != " " || parts[2].Text != "東京" {
		t.Fatalf("unexpected text parts: %+v", parts)
	}
	first, last := parts[0].Annotations, parts[2].Annotations
	if len(first) != 2 || first[0].URL != "https://example.com" || first[0].StartIndex != 0 ||
		first[0].EndIndex != 1 || first[1].FileID != "file_1" || first[1].Index != 2 {
		t.Fatalf("first part annotations = %+v", first)
	}
	if len(parts[1].Annotations) != 0 || len(last) != 1 || last[0].URL != "https://example.org" ||
		last[0].StartIndex != 0 || last[0].EndIndex != 2 {
		t.Fatalf("unexpected annotations on remaining parts: %+v", parts[1:])
	}
}

func TestDecodeStructuredOutput(t *testing.T) {
	const part = `{"type":"output_text","text":"42"}`
	message := func(phase, parts string) string {
		return `{"type":"message","status":"completed",` + phase + `"content":[` + parts + `]}`
	}
	final := message(`"phase":"final_answer",`, part)
	commentary := message(`"phase":"commentary",`, `{"type":"output_text","text":"draft"}`)
	for _, tc := range []struct {
		name, output string
		want         error
	}{
		{"commentary then answer", commentary + "," + final, nil},
		{"omitted phase", message("", part), nil},
		{"null phase", message(`"phase":null,`, part), nil},
		{"other phase", message(`"phase":"future",`, part), responses.ErrMissingOutput},
		{"empty phase", message(`"phase":"",`, part), responses.ErrMissingOutput},
		{"non-message", `{"type":"reasoning","content":[` + part + `]}`, responses.ErrMissingOutput},
		{"no output", "", responses.ErrMissingOutput},
		{"two messages", final + "," + final, responses.ErrAmbiguousOutput},
		{"two parts", message("", part+","+part), responses.ErrAmbiguousOutput},
		{"refusal after text", message("", part+`,{"type":"refusal"}`), responses.ErrOutputRefused},
		{"unfinished message", final + `,{"type":"message","status":"incomplete"}`, responses.ErrIncompleteOutput},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r responses.Response
			if err := json.Unmarshal([]byte(`{"status":"completed","output":[`+tc.output+`]}`), &r); err != nil {
				t.Fatal(err)
			}
			got := 7
			err := r.DecodeStructuredOutput(&got)
			want := 42
			if tc.want != nil {
				want = 7
			}
			if !errors.Is(err, tc.want) || got != want {
				t.Fatalf("got (%d, %v), want (%d, %v)", got, err, want, tc.want)
			}
		})
	}
}

func TestDecodeStructuredOutputErrorsAndNull(t *testing.T) {
	var dst *int
	for _, r := range []*responses.Response{nil, {Status: responses.ResponseStatusIncomplete}} {
		if err := r.DecodeStructuredOutput(&dst); !errors.Is(err, responses.ErrIncompleteOutput) {
			t.Fatalf("expected incomplete output, got %v", err)
		}
	}
	decode := func(text string, out any) error {
		r := responses.Response{Status: responses.ResponseStatusCompleted, Output: []responses.ResponseOutputItemUnion{
			{Type: "message", Status: "completed", Content: []responses.ResponseOutputMessageContentUnion{{Type: "output_text", Text: text}}},
		}}
		return r.DecodeStructuredOutput(out)
	}
	var syntax *json.SyntaxError
	if err := decode("42 {}", &dst); !errors.As(err, &syntax) {
		t.Fatalf("expected syntax error, got %v", err)
	}
	var mismatch *json.UnmarshalTypeError
	if err := decode("true", &dst); !errors.As(err, &mismatch) {
		t.Fatalf("expected type error, got %v", err)
	}
	var invalid *json.InvalidUnmarshalError
	if err := decode("42", nil); !errors.As(err, &invalid) {
		t.Fatalf("expected invalid destination, got %v", err)
	}
	dst = new(int)
	if err := decode("null", &dst); err != nil || dst != nil {
		t.Fatalf("expected nil, got (%v, %v)", dst, err)
	}
}
