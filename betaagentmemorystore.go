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

// BetaAgentMemoryStoreService contains methods and other services that help with
// interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaAgentMemoryStoreService] method instead.
type BetaAgentMemoryStoreService struct {
	Options []option.RequestOption
	Notes   BetaAgentMemoryStoreNoteService
}

// NewBetaAgentMemoryStoreService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewBetaAgentMemoryStoreService(opts ...option.RequestOption) (r BetaAgentMemoryStoreService) {
	r = BetaAgentMemoryStoreService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.Notes = NewBetaAgentMemoryStoreNoteService(opts...)
	return
}

// Create a memory store.
func (r *BetaAgentMemoryStoreService) New(ctx context.Context, body BetaAgentMemoryStoreNewParams, opts ...option.RequestOption) (res *MemoryStore, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	path := "agents/memory_stores"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a memory store.
func (r *BetaAgentMemoryStoreService) Get(ctx context.Context, storeID string, opts ...option.RequestOption) (res *MemoryStore, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/memory_stores/%s", storeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update a memory store.
func (r *BetaAgentMemoryStoreService) Update(ctx context.Context, storeID string, body BetaAgentMemoryStoreUpdateParams, opts ...option.RequestOption) (res *MemoryStore, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/memory_stores/%s", storeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List memory stores.
func (r *BetaAgentMemoryStoreService) List(ctx context.Context, query BetaAgentMemoryStoreListParams, opts ...option.RequestOption) (res *pagination.TokenPage[MemoryStore], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1"), option.WithResponseInto(&raw)}, opts...)
	path := "agents/memory_stores"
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

// List memory stores.
func (r *BetaAgentMemoryStoreService) ListAutoPaging(ctx context.Context, query BetaAgentMemoryStoreListParams, opts ...option.RequestOption) *pagination.TokenPageAutoPager[MemoryStore] {
	return pagination.NewTokenPageAutoPager(r.List(ctx, query, opts...))
}

type MemoryStore struct {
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
func (r MemoryStore) RawJSON() string { return r.JSON.raw }
func (r *MemoryStore) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentMemoryStoreNewParams struct {
	Name     param.Opt[string] `json:"name,omitzero"`
	Metadata map[string]string `json:"metadata,omitzero"`
	paramObj
}

func (r BetaAgentMemoryStoreNewParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentMemoryStoreNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentMemoryStoreNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentMemoryStoreUpdateParams struct {
	Name     param.Opt[string] `json:"name,omitzero"`
	Metadata map[string]string `json:"metadata,omitzero"`
	paramObj
}

func (r BetaAgentMemoryStoreUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentMemoryStoreUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentMemoryStoreUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentMemoryStoreListParams struct {
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Pass the next cursor from the previous page, even if that page was empty.
	Page param.Opt[string] `query:"page,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaAgentMemoryStoreListParams]'s query parameters as
// `url.Values`.
func (r BetaAgentMemoryStoreListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
