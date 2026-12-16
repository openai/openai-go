package responses_test

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/responses"
)

func TestConfigurationUpdateOutputToolDefinitions(t *testing.T) {
	const raw = `{
		"id": "cnfu_123",
		"type": "configuration_update",
		"tools": {"add": [
			{"definition": {"type": "function", "name": "lookup"}},
			{"definition": {"type": "code_interpreter", "container": {
				"type": "auto", "network_policy": {"type": "disabled"}
			}}}
		]}
	}`
	var item responses.ResponseOutputItemUnion
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		t.Fatal(err)
	}
	update, ok := item.AsAny().(responses.ResponseConfigurationUpdateItem)
	if !ok {
		t.Fatalf("unexpected output type %T", item.AsAny())
	}
	entries := update.Tools.AsIncrementalToolUpdate().Add
	if len(entries) != 2 {
		t.Fatalf("got %d tool entries, want 2", len(entries))
	}
	function := entries[0].AsToolDefinitionEntry().Definition.AsFunction()
	if function.Name != "lookup" || function.JSON.Strict.Raw() != respjson.Omitted || function.JSON.Parameters.Raw() != respjson.Omitted {
		t.Fatal("the function definition did not preserve omitted fields")
	}
	container := entries[1].AsToolDefinitionEntry().Definition.AsCodeInterpreter().Container
	if _, ok := container.NetworkPolicy.AsAny().(responses.ContainerNetworkPolicyDisabled); !ok {
		t.Fatal("the auto container lost its network policy")
	}
}

func TestConfigurationUpdateReplay(t *testing.T) {
	const history = `[
		{"id":"cnfu_add","type":"configuration_update","tools":{"add":[
			{"definition":{"type":"function","name":"lookup","async":true}},
			{"definition":{"type":"function","name":"search","strict":false,"parameters":{}}},
			{"definition":{"type":"function","name":"list","strict":true,"parameters":{"type":"object"}}}
		]}},
		{"id":"cnfu_replace","type":"configuration_update","tools":{"replace":[
			{"definition":{"type":"function","name":"lookup","strict":null,"parameters":null}}
		]}},
		{"id":"cnfu_clear","type":"configuration_update","tools":{"replace":[]}}
	]`
	var sent struct{ Input []any }
	client := openai.NewClient(
		option.WithBaseURL("https://example.invalid/v1/"),
		option.WithAPIKey("synthetic"),
		option.WithMiddleware(func(req *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
			var reply string
			switch req.URL.Path {
			case "/v1/responses/resp_1/input_items":
				reply = `{"object":"list","data":` + history + `,"has_more":false}`
			case "/v1/responses/compact":
				reply = `{"id":"cmp_1","object":"response.compaction","output":` + history + `}`
			case "/v1/responses":
				if err := json.NewDecoder(req.Body).Decode(&sent); err != nil {
					return nil, err
				}
				reply = `{"id":"resp_2","object":"response","output":[]}`
			default:
				t.Fatalf("unexpected path %q", req.URL.Path)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       io.NopCloser(strings.NewReader(reply)),
				Request:    req,
			}, nil
		}),
	)
	page, err := client.Responses.InputItems.List(t.Context(), "resp_1", responses.InputItemListParams{})
	if err != nil {
		t.Fatal(err)
	}
	compacted, err := client.Responses.Compact(t.Context(), responses.ResponseCompactParams{
		Model: "test", PreviousResponseID: param.NewOpt("resp_1"),
	})
	if err != nil {
		t.Fatal(err)
	}
	checkSchema := func(strict bool, parameters any) {
		t.Helper()
		if !strict || !reflect.DeepEqual(parameters, map[string]any{"type": "object"}) {
			t.Fatalf("got strict=%v, parameters=%#v, want true and an object schema", strict, parameters)
		}
	}
	for _, items := range [][]responses.ResponseItemUnion{page.Data, compacted.Output} {
		if len(items) != 3 {
			t.Fatalf("got %d updates, want 3", len(items))
		}
		added := items[0].AsConfigurationUpdate().Tools.Add
		replaced := items[1].AsConfigurationUpdate().Tools.Replace
		if len(added) != 3 || len(replaced) != 1 {
			t.Fatalf("got %d additions and %d replacements", len(added), len(replaced))
		}
		omitted := added[0].Definition.AsFunction()
		explicit := replaced[0].Definition.AsFunction()
		configured := added[2].Definition.AsFunction()
		checkSchema(configured.Strict, configured.Parameters)
		if omitted.JSON.Parameters.Raw() != respjson.Omitted || omitted.JSON.Strict.Raw() != respjson.Omitted {
			t.Fatal("omitted function fields changed during readback")
		}
		if explicit.JSON.Parameters.Raw() != respjson.Null || explicit.JSON.Strict.Raw() != respjson.Null {
			t.Fatal("explicit nulls changed during readback")
		}
	}

	beta, err := client.Beta.Responses.Compact(t.Context(), openai.BetaResponseCompactParams{
		Model: "test", PreviousResponseID: param.NewOpt("resp_1"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(beta.Output) != 3 || len(beta.Output[0].AsConfigurationUpdate().Tools.Add) != 3 {
		t.Fatal("missing beta tool definitions")
	}
	configured := beta.Output[0].AsConfigurationUpdate().Tools.Add[2].Definition.AsFunction()
	checkSchema(configured.Strict, configured.Parameters)

	var replay responses.ResponseInputParam
	if err = json.Unmarshal([]byte(compacted.JSON.Output.Raw()), &replay); err != nil {
		t.Fatal(err)
	}
	_, err = client.Responses.New(t.Context(), responses.ResponseNewParams{
		Model: "test", Input: responses.ResponseNewParamsInputUnion{OfInputItemList: replay},
	})
	if err != nil {
		t.Fatal(err)
	}
	var want []any
	if err = json.Unmarshal([]byte(history), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sent.Input, want) {
		t.Fatalf("replayed input = %#v, want %s", sent.Input, history)
	}
}
