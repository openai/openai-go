// Generate text with the Responses API.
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

	question := "Write me a haiku about computers"

	resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
		Model: openai.ChatModelGPT6_2Sol,
	})

	if err != nil {
		panic(errutil.Message(err))
	}

	fmt.Println(resp.OutputText())
}
