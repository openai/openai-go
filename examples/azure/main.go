// Generate text with Responses on Azure OpenAI.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set AZURE_OPENAI_API_KEY; replace the sample settings or use these flags.
//
//	go run . -endpoint https://YOUR-RESOURCE.openai.azure.com -api-version YOUR-API-VERSION -deployment YOUR-DEPLOYMENT
//
// See README.md for setup, expected output, and live tests.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/azure"
	"github.com/openai/openai-go/v3/responses"
)

func main() {
	apiKey := os.Getenv("AZURE_OPENAI_API_KEY")
	// Change these sample defaults for your Azure deployment, or override them with flags.
	apiVersion := flag.String("api-version", "2025-03-01-preview", "API version enabled for your Azure deployment")
	endpoint := flag.String("endpoint", "https://example-endpoint.openai.azure.com", "Azure OpenAI endpoint")
	deploymentName := flag.String("deployment", "model-name", "Azure model deployment name")
	flag.Parse()
	if apiKey == "" {
		panic("set AZURE_OPENAI_API_KEY")
	}

	client := openai.NewClient(
		azure.WithEndpoint(*endpoint, *apiVersion),
		azure.WithAPIKey(apiKey),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	question := "Write me a haiku about computers"

	resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
		Model: openai.ChatModel(*deploymentName),
	})

	if err != nil {
		panic(errutil.Message(err))
	}

	fmt.Println(resp.OutputText())
}
