// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/apiquery"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/pagination"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
)

// BetaAgentHistoryStoreService contains methods and other services that help with
// interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaAgentHistoryStoreService] method instead.
type BetaAgentHistoryStoreService struct {
	Options  []option.RequestOption
	Sessions BetaAgentHistoryStoreSessionService
}

// NewBetaAgentHistoryStoreService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewBetaAgentHistoryStoreService(opts ...option.RequestOption) (r BetaAgentHistoryStoreService) {
	r = BetaAgentHistoryStoreService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.Sessions = NewBetaAgentHistoryStoreSessionService(opts...)
	return
}

// Create a history store.
func (r *BetaAgentHistoryStoreService) New(ctx context.Context, body BetaAgentHistoryStoreNewParams, opts ...option.RequestOption) (res *HistoryStore, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	path := "agents/history_stores"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a history store.
func (r *BetaAgentHistoryStoreService) Get(ctx context.Context, storeID string, opts ...option.RequestOption) (res *HistoryStore, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/history_stores/%s", storeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update a history store name or metadata.
func (r *BetaAgentHistoryStoreService) Update(ctx context.Context, storeID string, body BetaAgentHistoryStoreUpdateParams, opts ...option.RequestOption) (res *HistoryStore, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/history_stores/%s", storeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List history stores.
func (r *BetaAgentHistoryStoreService) List(ctx context.Context, query BetaAgentHistoryStoreListParams, opts ...option.RequestOption) (res *pagination.TokenPage[HistoryStore], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1"), option.WithResponseInto(&raw)}, opts...)
	path := "agents/history_stores"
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

// List history stores.
func (r *BetaAgentHistoryStoreService) ListAutoPaging(ctx context.Context, query BetaAgentHistoryStoreListParams, opts ...option.RequestOption) *pagination.TokenPageAutoPager[HistoryStore] {
	return pagination.NewTokenPageAutoPager(r.List(ctx, query, opts...))
}

// Delete a history store without deleting its source sessions.
func (r *BetaAgentHistoryStoreService) Delete(ctx context.Context, storeID string, opts ...option.RequestOption) (res *HistoryStoreDeleted, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/history_stores/%s", storeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type HistoryStore struct {
	ID        string            `json:"id" api:"required"`
	CreatedAt int64             `json:"created_at" api:"required"`
	Metadata  map[string]string `json:"metadata" api:"required"`
	Name      string            `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Metadata    respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HistoryStore) RawJSON() string { return r.JSON.raw }
func (r *HistoryStore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HistoryStoreDeleted struct {
	ID      string `json:"id" api:"required"`
	Deleted bool   `json:"deleted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Deleted     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HistoryStoreDeleted) RawJSON() string { return r.JSON.raw }
func (r *HistoryStoreDeleted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentHistoryStoreNewParams struct {
	Name     param.Opt[string] `json:"name,omitzero"`
	Metadata map[string]string `json:"metadata,omitzero"`
	paramObj
}

func (r BetaAgentHistoryStoreNewParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentHistoryStoreNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentHistoryStoreNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentHistoryStoreUpdateParams struct {
	Name     param.Opt[string] `json:"name,omitzero"`
	Metadata map[string]string `json:"metadata,omitzero"`
	paramObj
}

func (r BetaAgentHistoryStoreUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentHistoryStoreUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentHistoryStoreUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentHistoryStoreListParams struct {
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Pass the next cursor from the previous page, even if that page was empty.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaAgentHistoryStoreListParams]'s query parameters as
// `url.Values`.
func (r BetaAgentHistoryStoreListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
