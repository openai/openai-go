package openai_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

func TestOrganizationWebhookNullableResponse(t *testing.T) {
	clearOpenAIEnvironment(t)
	const updatedAt = 1744200712
	const hint = "…3841"
	for _, present := range []bool{true, false} {
		t.Run(fmt.Sprintf("present=%t", present), func(t *testing.T) {
			const path = "/v1/organization/webhook_endpoints"
			const receiver = "https://receiver.example/hook"
			endpoint := map[string]any{
				"object": "webhook_endpoint", "id": "whe_test", "name": "example", "created_at": 1744100000,
				"event_types": []string{"safety.warning_issued"}, "url": receiver,
				"updated_at": nil, "signing_secret_hint": nil,
			}
			if present {
				endpoint["updated_at"] = updatedAt
				endpoint["signing_secret_hint"] = hint
			}
			var seen []string
			transport := paginationHTTPDoerFunc(func(req *http.Request) (*http.Response, error) {
				seen = append(seen, req.Method+" "+req.URL.Path)
				if req.Method == http.MethodPost {
					endpoint["signing_secret"] = "synthetic-only"
				}
				data, err := json.Marshal(endpoint)
				if err != nil {
					return nil, err
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": {"application/json"}},
					Body:       io.NopCloser(bytes.NewReader(data)),
					Request:    req,
				}, nil
			})
			client := openai.NewClient(
				option.WithBaseURL("https://example.test/v1/"),
				option.WithAdminAPIKey("synthetic-admin"),
				option.WithAPIKey("synthetic-project"),
				option.WithHTTPClient(transport),
				option.WithMaxRetries(0),
			)
			svc := client.Admin.Organization.Webhooks
			got, err := svc.Get(t.Context(), "whe_test")
			if err != nil {
				t.Fatal(err)
			}
			created, err := svc.New(t.Context(), openai.AdminOrganizationWebhookNewParams{
				Name: "example", URL: receiver, EventTypes: []string{"safety.warning_issued"},
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(seen) != 2 || seen[0] != "GET "+path+"/whe_test" || seen[1] != "POST "+path {
				t.Fatalf("unexpected requests: %v", seen)
			}
			if present {
				if got.UpdatedAt != updatedAt || created.UpdatedAt != updatedAt {
					t.Error("updated_at lost its value")
				}
				if got.SigningSecretHint != hint || created.SigningSecretHint != hint {
					t.Error("signing_secret_hint lost its value")
				}
			} else {
				if got.JSON.UpdatedAt.Raw() != "null" || created.JSON.UpdatedAt.Raw() != "null" {
					t.Error("updated_at lost explicit null")
				}
				if got.JSON.SigningSecretHint.Raw() != "null" || created.JSON.SigningSecretHint.Raw() != "null" {
					t.Error("signing_secret_hint lost explicit null")
				}
			}
		})
	}
}
