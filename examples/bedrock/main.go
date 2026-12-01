// Generate text with Responses on Amazon Bedrock Mantle.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set AWS_REGION and BEDROCK_MODEL; configure AWS credentials or a Bedrock bearer token.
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
	client, err := bedrock.NewClient(ctx, bedrock.Config{
		AWSRegion: os.Getenv("AWS_REGION"),
	})
	if err != nil {
		panic(errutil.Message(err))
	}

	model := os.Getenv("BEDROCK_MODEL")
	if model == "" {
		panic("set BEDROCK_MODEL to a model available in AWS_REGION")
	}
	response, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Model: openai.ChatModel(model),
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String("Write a haiku about cloud credentials."),
		},
	})
	if err != nil {
		panic(errutil.Message(err))
	}
	fmt.Println(response.OutputText())
}
