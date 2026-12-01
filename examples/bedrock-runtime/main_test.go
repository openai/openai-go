package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func TestResponsesOutput(t *testing.T) {
	for _, tc := range []struct {
		name         string
		stream, fail bool
	}{
		{name: "response"}, {name: "stream", stream: true},
		{name: "failed response", fail: true}, {name: "incomplete stream", stream: true, fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/responses" {
					t.Error("expected Responses endpoint")
				}
				var body struct {
					Model  string `json:"model"`
					Input  string `json:"input"`
					Stream bool   `json:"stream"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error("invalid request")
				}
				if body.Model != "fixture-model" || body.Input == "" || body.Stream != tc.stream {
					t.Error("incorrect Responses parameters")
				}
				if tc.stream {
					w.Header().Set("Content-Type", "text/event-stream")
					_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"Hello fixture\"}\n\n")
					if !tc.fail {
						_, _ = fmt.Fprint(w, "data: {\"type\":\"response.completed\"}\n\n")
					}
				} else {
					w.Header().Set("Content-Type", "application/json")
					status := "completed"
					if tc.fail {
						status = "failed"
					}
					_, _ = fmt.Fprintf(w, `{"status":%q,"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Hello fixture"}]}]}`, status)
				}
			}))
			defer server.Close()
			client := openai.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("synthetic-key"), option.WithHTTPClient(server.Client()), option.WithMaxRetries(0))
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = reader.Close() }()
			original := os.Stdout
			os.Stdout = writer
			defer func() { os.Stdout = original; _ = writer.Close() }()
			var failure any
			func() {
				defer func() { failure = recover() }()
				runResponse(context.Background(), client, "fixture-model", tc.stream)
			}()
			if closeErr := writer.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			output, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			if (failure != nil) != tc.fail {
				t.Errorf("failure=%v, want %v", failure != nil, tc.fail)
			}
			if !tc.fail && !strings.Contains(string(output), "Hello fixture") {
				t.Error("missing generated output")
			}
		})
	}
}
