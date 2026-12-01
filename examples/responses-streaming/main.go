// Stream text through the final Responses completion event.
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
	"fmt"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

func main() {
	client := openai.NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	question := "Tell me briefly about Doug Engelbart"

	stream := client.Responses.NewStreaming(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
		Model: openai.ChatModelGPT6_2Sol,
	})
	defer func() { _ = stream.Close() }()

	completed := false
	for stream.Next() {
		event := stream.Current()
		switch event.Type {
		case "response.output_text.delta":
			fmt.Print(event.Delta)
		case "response.completed":
			completed = true
		case "response.failed", "response.incomplete", "error":
			panic("response did not complete")
		}
	}

	if stream.Err() != nil {
		panic(errutil.Message(stream.Err()))
	}

	if !completed {
		panic("stream ended before response.completed")
	}
	fmt.Println()
}
