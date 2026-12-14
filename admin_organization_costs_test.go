package openai_test

import (
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/respjson"
)

func TestOrganizationCostsDimensions(t *testing.T) {
	for _, tc := range []struct {
		name, fields             string
		groupBy                  []string
		model, tokenType, window string
		emptyRaw                 string
	}{
		{
			name:      "grouped",
			fields:    `,"line_item":"input_tokens","model":"gpt-test","token_type":"input","completion_window":"8h"`,
			groupBy:   []string{"line_item", "completion_window"},
			model:     "gpt-test",
			tokenType: "input",
			window:    "8h",
		},
		{name: "null", emptyRaw: respjson.Null, fields: `,"model":null,"token_type":null,"completion_window":null`},
		{name: "omitted", emptyRaw: respjson.Omitted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			usage := openai.NewAdminOrganizationUsageService(
				option.WithBaseURL("https://example.invalid/v1/"),
				option.WithAdminAPIKey("synthetic"),
				option.WithMiddleware(func(req *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
					requests++
					query := req.URL.Query()
					if req.Method != http.MethodGet || req.URL.Path != "/v1/organization/costs" ||
						!slices.Equal(query["group_by[]"], tc.groupBy) || query.Get("page") != "current" {
						t.Fatalf("unexpected Costs request: %s %s", req.Method, req.URL)
					}
					body := `{"object":"page","has_more":true,"next_page":"next","data":[{
						"object":"bucket","start_time":86400,"end_time":172800,
						"results":[{"object":"organization.costs.result","amount":{"value":1,"currency":"usd"}` + tc.fields + `}]
					}]}`
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": {"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
					}, nil
				}),
			)
			page, err := usage.Costs(t.Context(), openai.AdminOrganizationUsageCostsParams{
				StartTime: 86400, GroupBy: tc.groupBy, Page: openai.String("current"),
			})
			if err != nil {
				t.Fatal(err)
			}
			if requests != 1 || !page.HasMore || page.NextPage != "next" || len(page.Data) != 1 || len(page.Data[0].Results) != 1 {
				t.Fatal("expected one Costs request and one result with a next page")
			}
			row := page.Data[0].Results[0]
			type costsResult = openai.AdminOrganizationUsageCostsResponseDataResultOrganizationCostsResult
			fromAny, ok := row.AsAny().(costsResult)
			if !ok {
				t.Fatalf("AsAny returned %T", row.AsAny())
			}
			for via, result := range map[string]costsResult{"AsOrganizationCostsResult": row.AsOrganizationCostsResult(), "AsAny": fromAny} {
				check := func(name, got, want string, field respjson.Field) {
					t.Helper()
					if got != want {
						t.Errorf("%s: %s = %q, want %q", via, name, got, want)
					}
					raw := tc.emptyRaw
					if want != "" {
						raw = strconv.Quote(want)
					}
					if field.Valid() != (want != "") || field.Raw() != raw {
						t.Errorf("%s: %s metadata = %q (valid %t), want %q", via, name, field.Raw(), field.Valid(), raw)
					}
				}
				check("model", result.Model, tc.model, result.JSON.Model)
				check("token_type", result.TokenType, tc.tokenType, result.JSON.TokenType)
				check("completion_window", result.CompletionWindow, tc.window, result.JSON.CompletionWindow)
			}
		})
	}
}
