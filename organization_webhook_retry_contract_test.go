package openai_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	openai "github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/internal/testutil"
	"github.com/openai/openai-go/v4/option"
)

type lostWebhookResponse struct{ requests atomic.Int32 }

func (transport *lostWebhookResponse) RoundTrip(req *http.Request) (*http.Response, error) {
	transport.requests.Add(1)
	if req.Body != nil {
		_ = req.Body.Close()
	}
	// The receiver accepted the request, but its reply never reached the caller.
	return nil, io.ErrUnexpectedEOF
}

func TestOrganizationWebhookMutationsDoNotReplayLostResponses(t *testing.T) {
	cases := map[string]func(context.Context, openai.AdminOrganizationWebhookService) error{
		"create": func(ctx context.Context, hooks openai.AdminOrganizationWebhookService) error {
			_, err := hooks.New(ctx, openai.AdminOrganizationWebhookNewParams{Name: "fixture", URL: "https://receiver.example", EventTypes: []string{"safety.warning_issued"}})
			return err
		},
		"test": func(ctx context.Context, hooks openai.AdminOrganizationWebhookService) error {
			_, err := hooks.Test(ctx, "whe_fixture", openai.AdminOrganizationWebhookTestParams{EventType: "safety.warning_issued"})
			return err
		},
		"rotate_secret": func(ctx context.Context, hooks openai.AdminOrganizationWebhookService) error {
			_, err := hooks.RotateSecret(ctx, "whe_fixture", openai.AdminOrganizationWebhookRotateSecretParams{})
			return err
		},
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			transport := &lostWebhookResponse{}
			hooks := openai.NewAdminOrganizationWebhookService(option.WithBaseURL("https://api.openai.com/v1"), option.WithAdminAPIKey("fixture"), option.WithHTTPClient(&http.Client{Transport: transport}))
			if err := call(context.Background(), hooks); err == nil {
				t.Fatal("expected the lost response to surface as an error")
			}
			if n := transport.requests.Load(); n != 1 {
				t.Fatalf("sent %d requests after a lost response, want 1", n)
			}
		})
	}
}

func TestOrganizationWebhookMockRequestOmitsAmbientHeaders(t *testing.T) {
	t.Setenv("OPENAI_CUSTOM_HEADERS", "X-Private-Fixture: synthetic-secret")
	t.Setenv("OPENAI_BASE_URL", "%")
	t.Setenv("OPENAI_ORG_ID", "")
	t.Setenv("OPENAI_PROJECT_ID", "synthetic-project")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			return // Mock server readiness check.
		}
		if r.Header.Get("Authorization") != "Bearer admin-fixture" {
			t.Error("webhook request did not use the synthetic admin key")
		}
		for _, name := range []string{"X-Private-Fixture", "OpenAI-Organization", "OpenAI-Project"} {
			if len(r.Header.Values(name)) != 0 {
				t.Errorf("mock received ambient header %q", name)
			}
		}
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()
	if !testutil.CheckTestServer(t, server.URL) {
		return
	}
	client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAPIKey("ordinary-fixture"), option.WithAdminAPIKey("admin-fixture"))
	_, err := client.Admin.Organization.Webhooks.Get(t.Context(), "whe_fixture")
	var response *openai.Error
	if !errors.As(err, &response) || response.StatusCode != http.StatusBadRequest {
		t.Fatal("expected the mock server to return HTTP 400")
	}
}
