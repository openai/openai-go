// Decode a structured Responses final answer into a Go value.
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
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/invopop/jsonschema"
	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/responses"
)

// A struct that will be converted to a Structured Outputs response schema.
//
// NOTE: Avoid using `omitempty` in JSON tags for structured output schemas. The
// jsonschema library interprets `omitempty` as "optional", excluding the field
// from the schema's "required" array. This can cause the API to reject the
// schema (with Strict: true) or the model to silently skip populating those fields.
type HistoricalComputer struct {
	Origin       Origin   `json:"origin" jsonschema_description:"The origin of the computer"`
	Name         string   `json:"full_name" jsonschema_description:"The name of the device model"`
	Legacy       string   `json:"legacy" jsonschema:"enum=positive,enum=neutral,enum=negative" jsonschema_description:"Its influence on the field of computing"`
	NotableFacts []string `json:"notable_facts" jsonschema_description:"A few key facts about the computer"`
}

// Use an alias so the reflector keeps the description inline with the object.
type Origin = struct {
	YearBuilt    int64  `json:"year_of_construction" jsonschema_description:"The year it was made"`
	Organization string `json:"organization" jsonschema_description:"The organization that was in charge of its development"`
}

func GenerateSchema[T any]() (map[string]any, error) {
	reflector := jsonschema.Reflector{AllowAdditionalProperties: false}
	var v T
	schema := reflector.Reflect(v)

	// Expand only the root object. Recursive fields still need its definition in $defs.
	if name, ok := strings.CutPrefix(schema.Ref, "#/$defs/"); ok {
		def := schema.Definitions[name]
		if def == nil {
			return nil, fmt.Errorf("missing schema definition for %q", name)
		}
		root := *def
		root.Definitions = schema.Definitions
		root.Version, root.ID, root.Anchor = schema.Version, schema.ID, schema.Anchor
		schema = &root
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("marshal JSON schema: %w", err)
	}
	// Preserve schema values as raw JSON so integer constraints are not rounded
	// through float64 before the SDK serializes the request.
	var rawSchema map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawSchema); err != nil {
		return nil, fmt.Errorf("decode JSON schema: %w", err)
	}
	result := make(map[string]any, len(rawSchema))
	for key, value := range rawSchema {
		result[key] = value
	}
	return result, nil
}

func historicalComputerParams(question string, schema map[string]any) responses.ResponseNewParams {
	return responses.ResponseNewParams{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String(question),
		},
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigUnionParam{
				OfJSONSchema: &responses.ResponseFormatTextJSONSchemaConfigParam{
					Name:        "historical_computer",
					Description: openai.String("Notable information about a computer"),
					Schema:      schema,
					Strict:      openai.Bool(true),
				},
			},
		},
	}
}

// This example expects one JSON text part from a completed final answer.
func historicalComputerFromResponse(response *responses.Response) (*HistoricalComputer, error) {
	if response.Status != responses.ResponseStatusCompleted {
		return nil, fmt.Errorf("response did not complete: %s", response.Status)
	}
	var text *string
	for _, item := range response.Output {
		if item.Type != "message" || (item.Phase != "" && item.Phase != responses.ResponseOutputMessagePhaseFinalAnswer) {
			continue
		}
		if item.Status != "completed" {
			return nil, errors.New("final output message did not complete")
		}
		for _, part := range item.Content {
			switch part.Type {
			case "refusal":
				return nil, errors.New("model refused the request")
			case "output_text":
				if text != nil {
					return nil, errors.New("expected one final JSON text part")
				}
				text = &part.Text
			}
		}
	}
	if text == nil {
		return nil, errors.New("response has no final JSON text")
	}
	// JSON decoding is not JSON Schema or business-rule validation.
	var computer *HistoricalComputer
	if err := json.Unmarshal([]byte(*text), &computer); err != nil {
		return nil, fmt.Errorf("decode historical computer: %w", err)
	}
	if computer == nil {
		return nil, errors.New("expected a JSON object, received null")
	}
	return computer, nil
}

func main() {
	client := openai.NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	question := "What computer ran the first neural network?"

	fmt.Print("> ")
	fmt.Println(question)

	schema, err := GenerateSchema[HistoricalComputer]()
	if err != nil {
		panic(errutil.Message(err))
	}

	response, err := client.Responses.New(ctx, historicalComputerParams(question, schema))
	if err != nil {
		panic(errutil.Message(err))
	}

	// Select the final answer before decoding its JSON into a Go struct.
	historicalComputer, err := historicalComputerFromResponse(response)
	if err != nil {
		panic(errutil.Message(err))
	}

	// Use the model's structured response with a native Go struct
	fmt.Printf("Name: %v\n", historicalComputer.Name)
	fmt.Printf("Year: %v\n", historicalComputer.Origin.YearBuilt)
	fmt.Printf("Org: %v\n", historicalComputer.Origin.Organization)
	fmt.Printf("Legacy: %v\n", historicalComputer.Legacy)
	fmt.Printf("Facts:\n")
	for i, fact := range historicalComputer.NotableFacts {
		fmt.Printf("%v. %v\n", i+1, fact)
	}
}
