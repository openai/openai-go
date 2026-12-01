// Discover and execute a deferred Responses function tool.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set OPENAI_API_KEY.
//
//	go run .
//
// See README.md for setup, expected output, and live tests.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/responses"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	client := openai.NewClient()
	params := responses.ResponseNewParams{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String("Discover and use lookup_item to look up A123. Report its name and stock count.")},
		Tools: []responses.ToolUnionParam{
			{OfToolSearch: &responses.ToolSearchToolParam{}},
			{OfFunction: &responses.FunctionToolParam{
				Name: "lookup_item", Description: openai.String("Look up a catalog item's name and stock count"),
				Strict: openai.Bool(true), DeferLoading: openai.Bool(true),
				Parameters: map[string]any{"type": "object", "properties": map[string]any{"item_id": map[string]any{"type": "string"}}, "required": []string{"item_id"}, "additionalProperties": false},
			}},
		},
	}
	response, err := client.Responses.New(ctx, params)
	if err != nil {
		panic(errutil.Message(err))
	}
	var outputs []responses.ResponseInputItemUnionParam
	for _, item := range response.Output {
		if item.Type != "function_call" {
			continue
		}
		var args struct {
			ItemID string `json:"item_id"`
		}
		if decodeErr := json.Unmarshal([]byte(item.AsFunctionCall().Arguments), &args); decodeErr != nil {
			panic(errutil.Message(decodeErr))
		}
		if item.Name != "lookup_item" || args.ItemID != "A123" {
			panic("unexpected catalog lookup")
		}
		fmt.Println("Tool executed: lookup_item A123")
		output := responses.ResponseInputItemParamOfFunctionCallOutput(`{"name":"Blue notebook","stock":7}`)
		output.OfFunctionCallOutput.CallID = openai.String(item.CallID)
		outputs = append(outputs, output)
	}
	if len(outputs) == 0 {
		panic("expected a deferred function call")
	}
	response, err = client.Responses.New(ctx, responses.ResponseNewParams{
		Model: params.Model, PreviousResponseID: openai.String(response.ID),
		Input: responses.ResponseNewParamsInputUnion{OfInputItemList: outputs},
	})
	if err != nil {
		panic(errutil.Message(err))
	}
	fmt.Println(response.OutputText())
}
