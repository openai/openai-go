package apijson

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/openai/openai-go/v4/packages/param"
)

type arrayDiscriminatedUnion struct {
	OfText    *arrayDiscriminatedText    `json:",omitzero,inline"`
	OfRefusal *arrayDiscriminatedRefusal `json:",omitzero,inline"`
	param.APIUnion
}

type arrayDiscriminatedText struct {
	Type        string                          `json:"type"`
	Text        string                          `json:"text"`
	Nested      arrayNestedDiscriminatedUnion   `json:"nested"`
	NestedParts []arrayNestedDiscriminatedUnion `json:"nested_parts"`
}

type arrayDiscriminatedRefusal struct {
	Type    string `json:"type"`
	Refusal string `json:"refusal"`
}

type arrayDiscriminatedList []arrayDiscriminatedUnion

func (r *arrayDiscriminatedList) UnmarshalJSON(data []byte) error {
	return UnmarshalRoot(data, r)
}

type arrayDiscriminatedHolder struct {
	Parts arrayDiscriminatedList `json:"parts"`
}

type arrayNestedDiscriminatedUnion struct {
	OfKnown *arrayNestedDiscriminatedKnown `json:",omitzero,inline"`
	param.APIUnion
}

type arrayNestedDiscriminatedKnown struct {
	Type string `json:"type"`
}

type sourceUnion struct {
	OfInline *inlineSource `json:",omitzero,inline"`
	OfStored *storedSource `json:",omitzero,inline"`
	param.APIUnion
}

type inlineSource struct {
	Inline string `json:"inline" api:"required"`
	Shared string `json:"shared,omitzero"`
}

type storedSource struct {
	Shared string `json:"shared" api:"required"`
	ID     string `json:"source.id" api:"required"`
}

func init() {
	RegisterUnion[sourceUnion](
		"type",
		Discriminator[inlineSource]("source"),
		Discriminator[storedSource]("source"),
	)
	RegisterUnion[arrayDiscriminatedUnion](
		"type",
		Discriminator[arrayDiscriminatedText]("text"),
		Discriminator[arrayDiscriminatedRefusal]("refusal"),
	)
	RegisterUnion[arrayNestedDiscriminatedUnion](
		"type",
		Discriminator[arrayNestedDiscriminatedKnown]("known"),
	)
}

func TestUnionSelectsOnlyUnambiguousRequiredKeys(t *testing.T) {
	for _, tc := range []struct {
		raw    string
		stored bool
	}{
		{`{"type":"source","shared":"v","source.id":"id"}`, true},
		{`{"type":"source","shared":"v","inline":"text"}`, false},
		{`{"type":"source","shared":"v"}`, false},
		{`{"type":"source","inline":"text","source.id":"id","shared":"v"}`, false},
		{`{"type":"source","source":{"id":"id"}}`, false},
	} {
		var got sourceUnion
		if err := UnmarshalRoot([]byte(tc.raw), &got); err != nil {
			t.Fatal(err)
		}
		if (got.OfStored != nil) != tc.stored || (got.OfInline != nil) == tc.stored {
			t.Errorf("%s decoded into the wrong variant: %#v", tc.raw, got)
		}
	}
}

func TestArrayDecoderPreservesUnknownDiscriminatedUnionVariant(t *testing.T) {
	var got arrayDiscriminatedHolder
	err := Unmarshal([]byte(`{"parts":[{"type":"extension","text":"unknown"},{"type":"text","text":"kept"}]}`), &got)
	if err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(got.Parts) != 2 {
		t.Fatalf("decoded parts = %d, want 2", len(got.Parts))
	}
	unknown, ok := got.Parts[0].Overrides()
	if !ok || !reflect.DeepEqual(unknown, json.RawMessage(`{"type":"extension","text":"unknown"}`)) {
		t.Fatalf("unknown union variant was not preserved: %#v", unknown)
	}
	if got.Parts[1].OfText == nil || got.Parts[1].OfText.Text != "kept" {
		t.Fatalf("supported union variant was not preserved: %#v", got.Parts[1])
	}
}

func TestArrayDecoderPropagatesKnownUnionElementExactness(t *testing.T) {
	cases := map[string]exactness{
		`{"parts":[{"type":"text","text":"kept","extra":true}]}`: extras,
		`{"parts":[{"type":"text","text":42}]}`:                  loose,
	}

	for raw, expected := range cases {
		t.Run(raw, func(t *testing.T) {
			var got arrayDiscriminatedHolder
			decoder := decoderBuilder{root: true}
			score, err := decoder.unmarshalWithExactness([]byte(raw), &got)
			if err != nil {
				t.Fatalf("Unmarshal returned error: %v", err)
			}
			if score != expected {
				t.Fatalf("exactness = %d, want %d", score, expected)
			}
		})
	}
}

type arrayExtendedUnion struct {
	OfBase  *arrayDiscriminatedUnion   `json:",omitzero,inline"`
	OfOther *arrayDiscriminatedRefusal `json:",omitzero,inline"`
	param.APIUnion
}

func (u *arrayExtendedUnion) UnmarshalJSON(data []byte) error {
	return UnmarshalRoot(data, u)
}

func TestArrayDecoderScoresCompositeUnionElements(t *testing.T) {
	const future = `{"type":"future","refusal":"keep"}`
	for raw, want := range map[string]exactness{
		`{"type":"text","text":"kept"}`:              exact,
		`{"type":"text","text":"kept","extra":true}`: extras,
		`{"type":"refusal","refusal":42}`:            loose,
	} {
		t.Run(raw, func(t *testing.T) {
			var got []arrayExtendedUnion
			d := decoderBuilder{root: true}
			score, err := d.unmarshalWithExactness([]byte("["+raw+","+future+"]"), &got)
			if err != nil || len(got) != 2 || score != want {
				t.Fatalf("score = %d, want %d, items = %d, err = %v", score, want, len(got), err)
			}
			if value, ok := got[1].Overrides(); !ok || !reflect.DeepEqual(value, json.RawMessage(future)) {
				t.Fatalf("future item = %#v, want original JSON", value)
			}
		})
	}
}

func TestArrayDecoderDoesNotPreserveMalformedUnionElement(t *testing.T) {
	var got arrayDiscriminatedHolder
	err := Unmarshal([]byte(`{"parts":[42,{"type":"text","text":"kept"}]}`), &got)
	if err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(got.Parts) != 0 {
		t.Fatalf("malformed element should keep the array invalid; decoded parts = %d", len(got.Parts))
	}
}

func TestUnknownDiscriminatedUnionStillErrorsOutsideArray(t *testing.T) {
	var got arrayDiscriminatedUnion
	if err := Unmarshal([]byte(`{"type":"extension","text":"unknown"}`), &got); err == nil {
		t.Fatal("unknown discriminated union unexpectedly decoded without an error")
	}
}

func TestArrayDecoderDoesNotPreserveNestedUnknownDiscriminatedUnion(t *testing.T) {
	var got arrayDiscriminatedHolder
	err := Unmarshal([]byte(`{"parts":[{"type":"text","text":"kept","nested":{"type":"extension"}}]}`), &got)
	if err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(got.Parts) != 1 || got.Parts[0].OfText == nil {
		t.Fatalf("known array element was not decoded: %#v", got.Parts)
	}
	if _, ok := got.Parts[0].OfText.Nested.Overrides(); ok {
		t.Fatal("nested unknown union was unexpectedly preserved")
	}
}

func TestArrayDecoderPreservesUnknownNestedArrayElement(t *testing.T) {
	var got arrayDiscriminatedHolder
	err := Unmarshal([]byte(`{"parts":[{"type":"text","text":"kept","nested_parts":[{"type":"extension"}]}]}`), &got)
	if err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(got.Parts) != 1 || got.Parts[0].OfText == nil || len(got.Parts[0].OfText.NestedParts) != 1 {
		t.Fatalf("nested array element was not decoded: %#v", got.Parts)
	}
	if _, ok := got.Parts[0].OfText.NestedParts[0].Overrides(); !ok {
		t.Fatal("unknown nested array element was not preserved")
	}
}

func TestMissingDiscriminatorStillErrors(t *testing.T) {
	var got arrayDiscriminatedUnion
	if err := Unmarshal([]byte(`{"text":"missing type"}`), &got); err == nil {
		t.Fatal("missing discriminator unexpectedly decoded without an error")
	}
}

func TestArrayDecoderDoesNotPreserveMissingDiscriminator(t *testing.T) {
	var got arrayDiscriminatedHolder
	if err := Unmarshal([]byte(`{"parts":[{"text":"missing type"},{"type":"text","text":"kept"}]}`), &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(got.Parts) != 0 {
		t.Fatalf("missing discriminator should keep the array invalid; decoded parts = %d", len(got.Parts))
	}
}

func TestArrayDecoderDoesNotPreserveWrongDiscriminatorType(t *testing.T) {
	var got arrayDiscriminatedHolder
	if err := Unmarshal([]byte(`{"parts":[{"type":42,"text":"wrong type"},{"type":"text","text":"kept"}]}`), &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(got.Parts) != 0 {
		t.Fatalf("wrong discriminator type should keep the array invalid; decoded parts = %d", len(got.Parts))
	}
}

type inlineSelectorConstant string

func (inlineSelectorConstant) Default() inlineSelectorConstant { return "" }

type inlineSelectorA struct {
	K     inlineSelectorConstant `json:"k" default:"x"`
	R     inlineSelectorConstant `json:"r" default:"a"`
	Value int                    `json:"value"`
}
type inlineSelectorB struct {
	K     inlineSelectorConstant `json:"k" default:"x"`
	R     inlineSelectorConstant `json:"r" default:"b"`
	Q     inlineSelectorConstant `json:"q" default:"q"`
	S     inlineSelectorConstant `json:"s" default:"c"`
	Value int                    `json:"value"`
}
type inlineSelectorC struct {
	Q     inlineSelectorConstant `json:"q" default:"q"`
	S     inlineSelectorConstant `json:"s" default:"d"`
	Value int                    `json:"value"`
}

func TestInlineUnionSelectionPreservesAmbiguousAndUnknownValues(t *testing.T) {
	for _, target := range []any{
		&struct {
			A inlineSelectorA `json:",inline"`
			B inlineSelectorB `json:",inline"`
			C inlineSelectorC `json:",inline"`
		}{},
		&struct {
			C inlineSelectorC `json:",inline"`
			B inlineSelectorB `json:",inline"`
			A inlineSelectorA `json:",inline"`
		}{},
	} {
		for _, tc := range []struct{ wire, selected string }{
			{`{"k":"x","r":"a","value":1}`, "A"},
			{`{"k":"x","r":"b","value":1}`, "B"},
			{`{"k":"x","r":"a","q":"q","s":"c","value":1}`, ""},
			{`{"k":"x","r":"future","value":1}`, ""},
			{`{"k":"x","r":null,"value":1}`, ""},
			{`{"k":"x","r":42,"value":1}`, ""},
			{`{"k":"x","value":1}`, ""},
			{`{"k":"future","r":"a","value":1}`, ""},
		} {
			if err := UnmarshalRoot([]byte(tc.wire), target); err != nil {
				t.Fatal(err)
			}
			value := reflect.ValueOf(target).Elem()
			for i := 0; i < value.NumField(); i++ {
				want := tc.selected == "" || value.Type().Field(i).Name == tc.selected
				if got := value.Field(i).FieldByName("Value").Int() == 1; got != want {
					t.Errorf("%s: %s selected=%v, want %v", tc.wire, value.Type().Field(i).Name, got, want)
				}
			}
		}
	}
}

// Both variants have the same shape. Only their registered enum values can
// distinguish them, even when each implements its own generated decoder.
type firstEnumParam struct {
	Kind string `json:"kind,omitzero" api:"required"`
	param.APIObject
}

type secondEnumParam firstEnumParam

func (p *firstEnumParam) UnmarshalJSON(data []byte) error  { return UnmarshalRoot(data, p) }
func (p *secondEnumParam) UnmarshalJSON(data []byte) error { return UnmarshalRoot(data, p) }

func init() {
	RegisterFieldValidator[firstEnumParam]("kind", "one", "two")
	RegisterFieldValidator[secondEnumParam]("kind", "three")
}

func TestUnionUsesParameterEnumValidation(t *testing.T) {
	var choice struct {
		First  *firstEnumParam  `json:",inline"`
		Second *secondEnumParam `json:",inline"`
		param.APIUnion
	}
	for _, kind := range []string{"three", "two", "unknown"} {
		if err := UnmarshalRoot([]byte(`{"kind":"`+kind+`"}`), &choice); err != nil {
			t.Fatal(err)
		}
		// An unknown value ties and retains the original first-match fallback.
		if kind == "three" {
			if choice.First != nil || choice.Second == nil || choice.Second.Kind != kind {
				t.Errorf("wrong variant for %q: %+v", kind, choice)
			}
		} else if choice.Second != nil || choice.First == nil || choice.First.Kind != kind {
			t.Errorf("wrong variant for %q: %+v", kind, choice)
		}
	}
}

func TestInlineUnionUsesRequiredEnum(t *testing.T) {
	var choice struct {
		First  firstEnumParam  `json:",inline"`
		Second secondEnumParam `json:",inline"`
	}
	for _, tc := range []struct{ kind, first, second string }{
		{"three", "", "three"},
		{"two", "two", ""},
		{"future", "future", "future"},
		{"one", "one", ""},
	} {
		if err := UnmarshalRoot([]byte(`{"kind":"`+tc.kind+`"}`), &choice); err != nil {
			t.Fatal(err)
		}
		if choice.First.Kind != tc.first || choice.Second.Kind != tc.second {
			t.Errorf("kind %q decoded as (%q, %q)", tc.kind, choice.First.Kind, choice.Second.Kind)
		}
	}
}
