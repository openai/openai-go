package param_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/responses"
)

func TestMarshalUnionPresenceAndErrors(t *testing.T) {
	type input = responses.ResponseNewParamsInputUnion
	override := param.Override[input](json.RawMessage(`"overridden"`))
	withValue := override
	withValue.OfString = param.NewOpt("")
	for _, tc := range []struct {
		input input
		want  string
	}{
		{input{}, "null"},
		{param.NullStruct[input](), "null"},
		{override, `"overridden"`},
		{withValue, `""`},
		{input{OfString: param.Null[string]()}, "null"},
		{input{OfInputItemList: responses.ResponseInputParam{}}, "[]"},
	} {
		got, err := tc.input.MarshalJSON()
		if err != nil || string(got) != tc.want {
			t.Errorf("got %s, %v, want %s", got, err, tc.want)
		}
	}

	// Count every present variant, including explicit null and empty lists.
	invalid := input{
		OfString:             param.Null[string](),
		OfInputItemList:      responses.ResponseInputParam{},
		OfMediaInputItemList: []responses.ResponseMediaInputItemUnionParam{},
	}
	data, err := invalid.MarshalJSON()
	var me *json.MarshalerError
	if data != nil || !errors.As(err, &me) || me.Type != reflect.TypeFor[input]() ||
		me.Err.Error() != "expected union to have only one present variant, got 3" {
		t.Fatalf("unexpected union error: %v", err)
	}
}

func TestMarshalUnionCustomMarshaler(t *testing.T) {
	var calls []string
	variant := recordedMarshaler{"variant", &calls, true}
	override := param.Override[responses.ResponseNewParamsInputUnion](recordedMarshaler{"override", &calls, false})

	// Reject conflicts before invoking any marshaler.
	if _, err := param.MarshalUnion(override, variant, "other"); err == nil || len(calls) != 0 {
		t.Fatalf("conflict returned %v, called %v", err, calls)
	}
	// An error from the selected variant must not fall back to the override.
	if _, err := param.MarshalUnion(override, variant); err == nil || len(calls) != 1 || calls[0] != "variant" {
		t.Fatalf("variant returned %v, called %v", err, calls)
	}
}

func BenchmarkResponseInputUnion(b *testing.B) {
	type input = responses.ResponseNewParamsInputUnion
	for _, tc := range []struct {
		name  string
		value input
	}{
		{"string", input{OfString: param.NewOpt("hello")}},
		{"empty", input{}},
		{"override", param.Override[input](json.RawMessage(`"raw"`))},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := tc.value.MarshalJSON(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run("conflict", func(b *testing.B) {
		value := input{OfString: param.NewOpt(""), OfInputItemList: responses.ResponseInputParam{}}
		b.ReportAllocs()
		for b.Loop() {
			if _, err := value.MarshalJSON(); err == nil {
				b.Fatal("expected a union conflict")
			}
		}
	})
}
