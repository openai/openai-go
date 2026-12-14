// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"

	"github.com/openai/openai-go/v4/internal/apiquery"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/pagination"
	"github.com/openai/openai-go/v4/packages/param"
)

// BetaAgentHistoryStoreSessionService contains methods and other services that
// help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaAgentHistoryStoreSessionService] method instead.
type BetaAgentHistoryStoreSessionService struct {
	Options []option.RequestOption
}

// NewBetaAgentHistoryStoreSessionService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaAgentHistoryStoreSessionService(opts ...option.RequestOption) (r BetaAgentHistoryStoreSessionService) {
	r = BetaAgentHistoryStoreSessionService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// List sessions enrolled in a history store.
func (r *BetaAgentHistoryStoreSessionService) List(ctx context.Context, storeID string, query BetaAgentHistoryStoreSessionListParams, opts ...option.RequestOption) (res *pagination.TokenPage[AgentSession], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1"), option.WithResponseInto(&raw)}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/history_stores/%s/sessions", storeID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List sessions enrolled in a history store.
func (r *BetaAgentHistoryStoreSessionService) ListAutoPaging(ctx context.Context, storeID string, query BetaAgentHistoryStoreSessionListParams, opts ...option.RequestOption) *pagination.TokenPageAutoPager[AgentSession] {
	return pagination.NewTokenPageAutoPager(r.List(ctx, storeID, query, opts...))
}

type BetaAgentHistoryStoreSessionListParams struct {
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Pass the next cursor from the previous page, even if that page was empty.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaAgentHistoryStoreSessionListParams]'s query parameters
// as `url.Values`.
func (r BetaAgentHistoryStoreSessionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
