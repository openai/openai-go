// Generate or stream text with Responses on Amazon Bedrock Runtime.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set AWS_REGION and BEDROCK_MODEL; configure AWS credentials. See README.md for bearer auth and streaming.
//
//	go run .
//
// See README.md for setup, expected output, and live tests.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/bedrock"
	"github.com/openai/openai-go/v4/responses"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	config := bedrock.Config{Endpoint: bedrock.EndpointRuntime, AWSRegion: os.Getenv("AWS_REGION")}
	switch authentication := os.Getenv("BEDROCK_AUTH"); authentication {
	case "", "sigv4":
		// The explicit SigV4 example must not silently select an ambient bearer.
		if err := os.Unsetenv("AWS_BEARER_TOKEN_BEDROCK"); err != nil {
			panic(errutil.Message(err))
		}
	case "bearer":
		config.APIKey = os.Getenv("AWS_BEARER_TOKEN_BEDROCK")
		if config.APIKey == "" {
			panic("bearer authentication requires AWS_BEARER_TOKEN_BEDROCK")
		}
	default:
		panic("BEDROCK_AUTH must be sigv4 or bearer")
	}
	client, err := bedrock.NewClient(ctx, config)
	if err != nil {
		panic(errutil.Message(err))
	}

	model := os.Getenv("BEDROCK_MODEL")
	if model == "" {
		panic("set BEDROCK_MODEL to an inference profile available in AWS_REGION")
	}
	runResponse(ctx, client, model, os.Getenv("BEDROCK_STREAM") == "1")
}

func runResponse(ctx context.Context, client openai.Client, model string, streaming bool) {
	params := responses.ResponseNewParams{
		Model: openai.ChatModel(model),
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String("Say hello from Amazon Bedrock Runtime!")},
	}
	if streaming {
		stream := client.Responses.NewStreaming(ctx, params)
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
		if streamErr := stream.Err(); streamErr != nil {
			panic(errutil.Message(streamErr))
		}
		if !completed {
			panic("stream ended before response.completed")
		}
		fmt.Println()
		return
	}
	response, err := client.Responses.New(ctx, params)
	if err != nil {
		panic(errutil.Message(err))
	}
	if response.Status != responses.ResponseStatusCompleted {
		panic("response did not complete")
	}
	fmt.Println(response.OutputText())
}
