package responses_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/openai/openai-go/v4/responses"
)

func TestToolParamOfFunctionDescription(t *testing.T) {
	schema := map[string]any{"type": "object"}
	for _, tt := range []struct {
		name        string
		tool        responses.ToolUnionParam
		strict      bool
		description any
	}{
		{"provided", responses.ToolParamOfFunctionWithDescription("lookup", "Find a record", schema, true), true, "Find a record"},
		{"empty", responses.ToolParamOfFunctionWithDescription("lookup", "", schema, false), false, ""},
		{"omitted", responses.ToolParamOfFunction("lookup", schema, false), false, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.tool)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"type": "function", "name": "lookup", "parameters": schema, "strict": tt.strict}
			if tt.description != nil {
				want["description"] = tt.description
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %s, want %v", data, want)
			}
		})
	}
}
