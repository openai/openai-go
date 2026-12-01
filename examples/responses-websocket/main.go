// Continue a Responses conversation over a WebSocket.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set OPENAI_API_KEY with Responses WebSocket access.
//
//	go run .
//
// See README.md for setup, expected output, and live tests.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(errutil.Message(err))
	}
}

func run() error {
	// OPENAI_API_KEY supplies Authorization independently of custom headers.
	client := openai.NewClient(option.WithHeader("X-Application", "my-application"))
	return runWithClient(client)
}

func runWithClient(client openai.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	connection, err := client.Responses.Connect(ctx, responses.ResponseConnectionOptions{},
		option.WithHeader("X-Request-Tag", "my-websocket-session"),
	)
	if err != nil {
		return err
	}
	defer func() { _ = connection.Close() }()
	// Custom headers are sent on the opening handshake. Reconnect preserves
	// these options and reruns any configured authentication middleware.
	first := responses.ResponsesClientEventResponseCreateParam{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponsesClientEventResponseCreateInputUnionParam{OfString: openai.String("Say hello.")},
	}
	if err = connection.Create(ctx, first); err != nil {
		return err
	}
	response, err := connection.FinalResponse(ctx)
	if err != nil {
		return err
	}
	if response.Status != responses.ResponseStatusCompleted {
		return errors.New("first response did not complete")
	}
	// Every turn is response.create. Send only new input with the previous ID.
	if err = connection.Create(ctx, responses.ResponsesClientEventResponseCreateParam{
		Model:              openai.ChatModelGPT6_2Sol,
		PreviousResponseID: openai.String(response.ID),
		Input:              responses.ResponsesClientEventResponseCreateInputUnionParam{OfString: openai.String("Now say it in French.")},
	}); err != nil {
		return err
	}
	response, err = connection.FinalResponse(ctx)
	if err != nil {
		return err
	}
	if response.Status != responses.ResponseStatusCompleted {
		return errors.New("continuation did not complete")
	}
	fmt.Println(response.OutputText())
	log.Printf("Continuation finished with status %s", errutil.Status(string(response.Status)))
	return nil
}
