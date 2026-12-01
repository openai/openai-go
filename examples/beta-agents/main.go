// Run a Beta Agent with a local catalog tool and delete the completed session.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set OPENAI_API_KEY with Beta Agents access.
//
//	go run .
//
// See README.md for setup, expected output, and live tests.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v3"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	client := openai.NewClient()
	stream := client.Beta.Agents.Sessions.NewStreaming(ctx, openai.BetaAgentSessionNewParams{
		Agent: openai.BetaAgentSessionNewParamsAgent{
			Model: openai.String("gpt-6.2-sol"),
			Tools: []openai.AgentToolParamUnion{
				openai.AgentToolParamOfParamFunction("Look up a catalog item", "lookup", map[string]any{
					"type": "object", "properties": map[string]any{"id": map[string]any{"type": "string"}},
					"required": []string{"id"}, "additionalProperties": false,
				}),
			},
		},
		Environment: openai.EnvironmentParamUnion{OfParamNone: &openai.EnvironmentParamNone{}},
		Input:       openai.BetaAgentSessionNewParamsInputUnion{OfString: openai.String("Use lookup to find item A123 and report its name and stock count.")},
		ToolHandlers: map[string]openai.AgentToolHandler{
			"lookup": func(_ context.Context, args map[string]any) (any, error) {
				if args["id"] != "A123" {
					return nil, fmt.Errorf("unknown catalog item")
				}
				fmt.Println("Tool executed: lookup A123")
				return map[string]any{"name": "Blue notebook", "stock": 7}, nil
			},
		},
	})
	defer func() { _ = stream.Close() }()
	result, err := openai.BetaAgentSessionFinalResult(stream)
	if err != nil {
		panic(errutil.Message(err))
	}
	fmt.Println(result.OutputText())
	// Delete the completed demo session; failed requests may require manual cleanup.
	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cleanupCancel()
	if _, err := client.Beta.Agents.Sessions.Delete(cleanupCtx, result.SessionID()); err != nil {
		panic(errutil.Message(err))
	}
	fmt.Println("Session deleted")
}
