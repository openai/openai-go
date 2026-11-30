package openai_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/packages/respjson"
	"github.com/openai/openai-go/v3/responses"
)

func TestCompactionSafetyIdentifierTransport(t *testing.T) {
	const input = "Synthetic conversation to compact"
	for _, route := range []struct {
		name, query string
	}{
		{"stable", ""},
		{"beta", "beta=true"},
	} {
		for _, tc := range []struct {
			name, field, value, raw string
			valid                   bool
		}{
			{"value", `,"safety_identifier":"synthetic-compact-user-42"`, "synthetic-compact-user-42", `"synthetic-compact-user-42"`, true},
			{"null", `,"safety_identifier":null`, "", respjson.Null, false},
			{"omitted", "", "", respjson.Omitted, false},
		} {
			t.Run(route.name+"/"+tc.name, func(t *testing.T) {
				calls := 0
				client := openai.NewClient(
					option.WithAPIKey("synthetic-key"),
					option.WithBaseURL("https://example.invalid/v1"),
					option.WithMaxRetries(0),
					option.WithHTTPClient(compactionIDHTTPDoer(func(r *http.Request) (*http.Response, error) {
						calls++
						if r.Method != http.MethodPost || r.URL.Path != "/v1/responses/compact" || r.URL.RawQuery != route.query {
							t.Fatalf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
						}
						var request struct {
							Input string `json:"input"`
						}
						if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
							t.Fatal(err)
						}
						if request.Input != input {
							t.Fatalf("request input = %q; want %q", request.Input, input)
						}
						body := `{"id":"cmp_transport_fixture","object":"response.compaction","created_at":1,"output":[],"usage":{}` + tc.field + `}`
						return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
					})),
				)
				var value string
				var metadata respjson.Field
				if route.name == "beta" {
					result, err := client.Beta.Responses.Compact(t.Context(), openai.BetaResponseCompactParams{
						Model: openai.BetaResponseCompactParamsModelGPT6_2Astra,
						Input: openai.BetaResponseCompactParamsInputUnion{OfString: openai.String(input)},
					})
					if err != nil {
						t.Fatal(err)
					}
					value, metadata = result.SafetyIdentifier, result.JSON.SafetyIdentifier
				} else {
					result, err := client.Responses.Compact(t.Context(), responses.ResponseCompactParams{
						Model: responses.ResponseCompactParamsModelGPT6_2Astra,
						Input: responses.ResponseCompactParamsInputUnion{OfString: openai.String(input)},
					})
					if err != nil {
						t.Fatal(err)
					}
					value, metadata = result.SafetyIdentifier, result.JSON.SafetyIdentifier
				}
				if calls != 1 {
					t.Fatalf("transport called %d times; want one", calls)
				}
				if value != tc.value {
					t.Fatalf("decoded compaction SafetyIdentifier = %q; want %q", value, tc.value)
				}
				if metadata.Valid() != tc.valid || metadata.Raw() != tc.raw {
					t.Fatalf("SafetyIdentifier metadata valid=%v raw=%q; want valid=%v raw=%q", metadata.Valid(), metadata.Raw(), tc.valid, tc.raw)
				}
			})
		}
	}
}
