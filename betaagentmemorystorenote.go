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

// BetaAgentMemoryStoreNoteService contains methods and other services that help
// with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaAgentMemoryStoreNoteService] method instead.
type BetaAgentMemoryStoreNoteService struct {
	Options []option.RequestOption
}

// NewBetaAgentMemoryStoreNoteService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaAgentMemoryStoreNoteService(opts ...option.RequestOption) (r BetaAgentMemoryStoreNoteService) {
	r = BetaAgentMemoryStoreNoteService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Create a memory note.
func (r *BetaAgentMemoryStoreNoteService) New(ctx context.Context, storeID string, body BetaAgentMemoryStoreNoteNewParams, opts ...option.RequestOption) (res *MemoryNote, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/memory_stores/%s/notes", storeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a memory note.
func (r *BetaAgentMemoryStoreNoteService) Get(ctx context.Context, storeID string, noteID string, opts ...option.RequestOption) (res *MemoryNote, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	if noteID == "" {
		err = errors.New("missing required note_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/memory_stores/%s/notes/%s", storeID, noteID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update a memory note.
func (r *BetaAgentMemoryStoreNoteService) Update(ctx context.Context, storeID string, noteID string, body BetaAgentMemoryStoreNoteUpdateParams, opts ...option.RequestOption) (res *MemoryNote, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	if noteID == "" {
		err = errors.New("missing required note_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/memory_stores/%s/notes/%s", storeID, noteID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List memory notes.
func (r *BetaAgentMemoryStoreNoteService) List(ctx context.Context, storeID string, query BetaAgentMemoryStoreNoteListParams, opts ...option.RequestOption) (res *pagination.CursorPage[MemoryNoteMetadata], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1"), option.WithResponseInto(&raw)}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/memory_stores/%s/notes", storeID)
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

// List memory notes.
func (r *BetaAgentMemoryStoreNoteService) ListAutoPaging(ctx context.Context, storeID string, query BetaAgentMemoryStoreNoteListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[MemoryNoteMetadata] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, storeID, query, opts...))
}

// Delete a memory note.
func (r *BetaAgentMemoryStoreNoteService) Delete(ctx context.Context, storeID string, noteID string, body BetaAgentMemoryStoreNoteDeleteParams, opts ...option.RequestOption) (res *MemoryNoteDeleted, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if storeID == "" {
		err = errors.New("missing required store_id parameter")
		return nil, err
	}
	if noteID == "" {
		err = errors.New("missing required note_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/memory_stores/%s/notes/%s", storeID, noteID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

type MemoryNote struct {
	ID        string `json:"id" api:"required"`
	Content   string `json:"content" api:"required"`
	CreatedAt int64  `json:"created_at" api:"required"`
	Path      string `json:"path" api:"required"`
	Revision  int64  `json:"revision" api:"required"`
	UpdatedAt int64  `json:"updated_at" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Content     respjson.Field
		CreatedAt   respjson.Field
		Path        respjson.Field
		Revision    respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemoryNote) RawJSON() string { return r.JSON.raw }
func (r *MemoryNote) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MemoryNoteDeleted struct {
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
func (r MemoryNoteDeleted) RawJSON() string { return r.JSON.raw }
func (r *MemoryNoteDeleted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MemoryNoteMetadata struct {
	ID        string `json:"id" api:"required"`
	CreatedAt int64  `json:"created_at" api:"required"`
	Path      string `json:"path" api:"required"`
	Revision  int64  `json:"revision" api:"required"`
	UpdatedAt int64  `json:"updated_at" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Path        respjson.Field
		Revision    respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemoryNoteMetadata) RawJSON() string { return r.JSON.raw }
func (r *MemoryNoteMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentMemoryStoreNoteNewParams struct {
	Content string `json:"content" api:"required"`
	Path    string `json:"path" api:"required"`
	paramObj
}

func (r BetaAgentMemoryStoreNoteNewParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentMemoryStoreNoteNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentMemoryStoreNoteNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentMemoryStoreNoteUpdateParams struct {
	Content          string `json:"content" api:"required"`
	ExpectedRevision int64  `json:"expected_revision" api:"required"`
	paramObj
}

func (r BetaAgentMemoryStoreNoteUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentMemoryStoreNoteUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentMemoryStoreNoteUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentMemoryStoreNoteListParams struct {
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	Limit param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaAgentMemoryStoreNoteListParams]'s query parameters as
// `url.Values`.
func (r BetaAgentMemoryStoreNoteListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaAgentMemoryStoreNoteDeleteParams struct {
	ExpectedRevision int64 `query:"expected_revision" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [BetaAgentMemoryStoreNoteDeleteParams]'s query parameters as
// `url.Values`.
func (r BetaAgentMemoryStoreNoteDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
