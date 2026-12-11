package examples_test

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	wire "github.com/coder/websocket"
)

func mockEnvironment(t *testing.T, handler http.HandlerFunc) []string {
	t.Helper()
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		t.Skip("subprocess TLS fixture requires a platform that honors SSL_CERT_FILE")
	}
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	certPath := filepath.Join(t.TempDir(), "fixture-ca.pem")
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	// Prevent ambient credentials or custom headers from entering mock requests.
	var env []string
	for _, value := range os.Environ() {
		if !strings.HasPrefix(value, "OPENAI_") && !strings.HasPrefix(value, "SSL_CERT_FILE=") {
			env = append(env, value)
		}
	}
	return append(env, "OPENAI_API_KEY=synthetic-key", "OPENAI_BASE_URL="+server.URL+"/v1", "SSL_CERT_FILE="+certPath)
}

func TestResponsesStreamCompletion(t *testing.T) {
	binary := buildExample(t, "responses-streaming")
	for _, test := range []struct {
		name, ending string
		success      bool
	}{
		{"completed", `{"type":"response.completed","response":{"status":"completed"}}`, true},
		{"failed", `{"type":"response.failed"}`, false},
		{"incomplete", `{"type":"response.incomplete"}`, false},
		{"truncated", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			env := mockEnvironment(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/responses" {
					t.Error("wrong endpoint")
				}
				w.Header().Set("Content-Type", "text/event-stream")
				// output_text.done is not the final response; failure may follow it.
				_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"Hello fixture\"}\n\n")
				_, _ = fmt.Fprint(w, "data: {\"type\":\"response.output_text.done\",\"text\":\"Hello fixture\"}\n\n")
				if test.ending != "" {
					_, _ = fmt.Fprintf(w, "data: %s\n\n", test.ending)
				}
			})
			stdout, _, err := runExample(t, binary, t.TempDir(), env)
			if (err == nil) != test.success {
				t.Fatalf("program success = %v, want %v", err == nil, test.success)
			}
			requireOutput(t, stdout, "Hello fixture")
		})
	}
}

func TestVectorStoreCleanupOnBatchFailure(t *testing.T) {
	binary := buildExample(t, "vectorstorefilebatch")
	var deletedFile, deletedStore atomic.Bool
	env := mockEnvironment(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /v1/files":
			_, _ = fmt.Fprint(w, `{"id":"file-fixture"}`)
		case "POST /v1/vector_stores":
			_, _ = fmt.Fprint(w, `{"id":"vs-fixture"}`)
		case "POST /v1/vector_stores/vs-fixture/file_batches":
			_, _ = fmt.Fprint(w, `{"id":"batch-fixture","status":"failed","file_counts":{"failed":1,"completed":0}}`)
		case "GET /v1/vector_stores/vs-fixture/file_batches/batch-fixture":
			_, _ = fmt.Fprint(w, `{"id":"batch-fixture","status":"failed","file_counts":{"failed":1,"completed":0}}`)
		case "DELETE /v1/files/file-fixture":
			deletedFile.Store(true)
			_, _ = fmt.Fprint(w, `{"deleted":true}`)
		case "DELETE /v1/vector_stores/vs-fixture":
			deletedStore.Store(true)
			_, _ = fmt.Fprint(w, `{"deleted":true}`)
		default:
			t.Errorf("unexpected synthetic request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/fixture.txt", []byte("synthetic catalog"), 0600); err != nil {
		t.Fatal(err)
	}
	_, _, err := runExample(t, binary, dir, env, "--", "fixture.txt")
	if err == nil {
		t.Error("failed indexing must fail the program")
	}
	if !deletedFile.Load() || !deletedStore.Load() {
		t.Error("resources were not cleaned up after failure")
	}
}

func TestWebsocketConversation(t *testing.T) {
	binary := buildExample(t, "responses-websocket")
	env := mockEnvironment(t, func(w http.ResponseWriter, r *http.Request) {
		socket, err := wire.Accept(w, r, nil)
		if err != nil {
			t.Error("websocket handshake failed")
			return
		}
		defer func() { _ = socket.CloseNow() }()
		for i := 0; i < 2; i++ {
			_, data, readErr := socket.Read(context.Background())
			if readErr != nil {
				t.Error("websocket request missing")
				return
			}
			var event map[string]json.RawMessage
			if decodeErr := json.Unmarshal(data, &event); decodeErr != nil {
				t.Error("invalid websocket request")
				return
			}
			if string(event["type"]) != `"response.create"` {
				t.Error("wrong websocket event")
			}
			if i == 1 && string(event["previous_response_id"]) != `"response-first"` {
				t.Error("continuation did not reference first response")
			}
			text := "Hello"
			if i == 1 {
				text = "Bonjour"
			}
			data = []byte(fmt.Sprintf(`{"type":"response.completed","response":{"id":"response-first","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":%q}]}]}}`, text))
			if writeErr := socket.Write(context.Background(), wire.MessageText, data); writeErr != nil {
				t.Error("websocket response failed")
				return
			}
		}
		// Let the client consume queued events and close normally.
		_ = socket.Close(wire.StatusNormalClosure, "")
	})
	output, stderr, err := runExample(t, binary, t.TempDir(), env)
	if err != nil {
		t.Fatal("websocket program failed")
	}
	requireOutput(t, output, "Bonjour")
	requireOutput(t, stderr, "status completed")
}

func TestAzureConfigurationFlags(t *testing.T) {
	binary := buildExample(t, "azure")
	var called atomic.Bool
	env := mockEnvironment(t, func(w http.ResponseWriter, r *http.Request) {
		called.Store(true)
		if r.Method != http.MethodPost || r.URL.Path != "/openai/responses" || r.URL.Query().Get("api-version") != "fixture-version" {
			t.Error("Azure endpoint or API version flag was not used")
		}
		if r.Header.Get("api-key") != "synthetic-azure-key" || r.Header.Get("Authorization") != "" {
			t.Error("Azure request did not use only the Azure credential")
		}
		var body struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "fixture-deployment" {
			t.Error("Azure deployment flag was not used")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Hello Azure fixture"}]}]}`)
	})
	var endpoint string
	for _, entry := range env {
		if strings.HasPrefix(entry, "OPENAI_BASE_URL=") {
			endpoint = strings.TrimSuffix(strings.TrimPrefix(entry, "OPENAI_BASE_URL="), "/v1")
		}
	}
	env = append(env, "AZURE_OPENAI_API_KEY=synthetic-azure-key")
	output, _, err := runExample(t, binary, t.TempDir(), env, "-endpoint", endpoint, "-api-version", "fixture-version", "-deployment", "fixture-deployment")
	if err != nil {
		t.Fatal("Azure example failed")
	}
	if !called.Load() {
		t.Error("Azure endpoint was not called")
	}
	requireOutput(t, output, "Hello Azure fixture")
}

func TestRetryNotifications(t *testing.T) {
	output, _, err := runExample(t, buildExample(t, "retries"), t.TempDir(), []string{})
	if err != nil {
		t.Fatalf("local retry example failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want two retries and one summary", len(lines))
	}
	call, _, _ := strings.Cut(lines[0], " ")
	for _, line := range lines {
		if call == "call=" || !strings.HasPrefix(line, call+" ") {
			t.Fatal("expected one shared call ID")
		}
	}
	requireOutput(t, lines[0], "status=429 next=2/3 wait=25ms source=retry-after-ms")
	requireOutput(t, lines[1], "status=503 next=3/3 wait=50ms source=retry-after$")
	requireOutput(t, lines[2], "status=200 outcome=success sends=3 retries=2 waited=")
}
