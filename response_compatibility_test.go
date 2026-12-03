package openai_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

// Callers depend on the typed page, even if a request-only test discards it.
var _ func(
	*openai.AdminOrganizationUsageService, context.Context,
	openai.AdminOrganizationUsageCostsParams, ...option.RequestOption,
) (*openai.AdminOrganizationUsageCostsResponse, error) = (*openai.AdminOrganizationUsageService).Costs

func TestReleasedCostsPage(t *testing.T) {
	var page openai.AdminOrganizationUsageCostsResponse
	const body = `{"object":"page","has_more":true,"next_page":"second","data":[{"object":"bucket","results":[{"object":"organization.costs.result","amount":{"value":1.25,"currency":"usd"},"example_label":"example","example_kind":"input"}]}]}`
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatal(err)
	}
	if !page.HasMore || page.NextPage != "second" || len(page.Data) != 1 || len(page.Data[0].Results) != 1 {
		t.Fatal("missing Costs page or bucket")
	}
	result := page.Data[0].Results[0].AsOrganizationCostsResult()
	if result.Amount.Value != 1.25 || result.JSON.ExtraFields["example_label"].Raw() != `"example"` || result.JSON.ExtraFields["example_kind"].Raw() != `"input"` {
		t.Fatal("lost amount or extra fields on Costs result")
	}
}

func TestReleasedKeyResponseFields(t *testing.T) {
	var key openai.ProjectAPIKey
	var account openai.AdminOrganizationProjectServiceAccountNewResponseAPIKey
	var issued openai.AdminOrganizationProjectServiceAccountAPIKeyNewResponse
	const extra = `{"example_value":5}`
	for _, dst := range []any{&key, &account, &issued} {
		if err := json.Unmarshal([]byte(`{"example_object":`+extra+`}`), dst); err != nil {
			t.Fatal(err)
		}
	}
	for name, got := range map[string]string{
		"project key":         key.JSON.ExtraFields["example_object"].Raw(),
		"service account":     account.JSON.ExtraFields["example_object"].Raw(),
		"service account key": issued.JSON.ExtraFields["example_object"].Raw(),
	} {
		if got != extra {
			t.Errorf("%s example_object = %q, want %q", name, got, extra)
		}
	}
}

// Compile existing positional literals against the candidate. The order is intentional.
func TestReleasedResponseLiterals(_ *testing.T) {
	var r openai.AdminOrganizationUsageCostsResponseDataResultOrganizationCostsResult
	_ = openai.AdminOrganizationUsageCostsResponseDataResultOrganizationCostsResult{r.Object, r.Amount, r.APIKeyID, r.APISource, r.LineItem, r.ProjectID, r.Quantity, r.QuantityUnit, r.UserID, r.JSON}
	var k openai.ProjectAPIKey
	_ = openai.ProjectAPIKey{k.ID, k.CreatedAt, k.LastUsedAt, k.Name, k.Object, k.Owner, k.OwnerProjectAccess, k.RedactedValue, k.ExpiresAt, k.JSON}
	var a openai.AdminOrganizationProjectServiceAccountNewResponseAPIKey
	_ = openai.AdminOrganizationProjectServiceAccountNewResponseAPIKey{a.ID, a.CreatedAt, a.Name, a.Object, a.Value, a.ExpiresAt, a.JSON}
	var s openai.AdminOrganizationProjectServiceAccountAPIKeyNewResponse
	_ = openai.AdminOrganizationProjectServiceAccountAPIKeyNewResponse{s.ID, s.CreatedAt, s.Name, s.Object, s.Value, s.ExpiresAt, s.JSON}
	var agent openai.Subagent
	_ = openai.Subagent{agent.ID, agent.ClosedAt, agent.Instructions, agent.Name, agent.Object, agent.OpenedAt, agent.ParentAgentID, agent.SessionID, agent.Status, agent.JSON}
	var b openai.BetaCompactedResponse
	_ = openai.BetaCompactedResponse{b.ID, b.CreatedAt, b.Object, b.Output, b.Usage, b.Image, b.SafetyIdentifier, b.ServiceTier, b.JSON}
}
