package apijson_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4/responses"
)

func TestResponseMetadataMap(t *testing.T) {
	// Typed maps keep the last duplicate value. The enclosing response still
	// exposes the original object, including escapes and duplicate keys.
	const raw = `{"a.b":"first","a\u002eb":"last","":"empty","雪":"ice"}`
	var r responses.Response
	if err := json.Unmarshal([]byte(`{"metadata":`+raw+`}`), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Metadata) != 3 || r.Metadata["a.b"] != "last" || r.Metadata[""] != "empty" ||
		r.Metadata["雪"] != "ice" || !r.JSON.Metadata.Valid() || r.JSON.Metadata.Raw() != raw {
		t.Fatal("metadata map or raw field changed")
	}

	for _, tc := range []struct {
		input, raw string
		valid      bool
	}{
		{`{}`, "", false},
		{`{"metadata":null}`, "null", false},
		{`{"metadata":{}}`, "{}", true},
		{`{"metadata":[]}`, "[]", false},
	} {
		var got responses.Response
		if err := json.Unmarshal([]byte(tc.input), &got); err != nil {
			t.Fatal(err)
		}
		if (got.Metadata != nil) != tc.valid || got.JSON.Metadata.Valid() != tc.valid || got.JSON.Metadata.Raw() != tc.raw {
			t.Errorf("unexpected metadata for %s", tc.input)
		}
	}
}

func BenchmarkResponseMetadataMap(b *testing.B) {
	for _, size := range []int{1, 16, 256} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			fields := make([]string, size)
			for i := range fields {
				fields[i] = fmt.Sprintf(`"key_%d":"val"`, i)
			}
			data := []byte(`{"metadata":{` + strings.Join(fields, ",") + `}}`)
			b.ReportAllocs()
			for b.Loop() {
				var r responses.Response
				if err := json.Unmarshal(data, &r); err != nil || len(r.Metadata) != size {
					b.Fatal("metadata decode failed")
				}
			}
		})
	}
}
