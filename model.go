// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/apiquery"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/pagination"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

// List and describe the various models available in the API.
//
// ModelService contains methods and other services that help with interacting with
// the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewModelService] method instead.
type ModelService struct {
	Options []option.RequestOption
}

// NewModelService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewModelService(opts ...option.RequestOption) (r ModelService) {
	r = ModelService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Retrieves a model instance, providing basic information about the model such as
// the owner and permissioning.
func (r *ModelService) Get(ctx context.Context, model string, opts ...option.RequestOption) (res *Model, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if model == "" {
		err = errors.New("missing required model parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("models/%s", model)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Lists the models available to your organization.
//
// When pagination is enabled, the response includes `first_id`, `last_id`, and
// `has_more`. When pagination is disabled, the full list is returned with only
// `object` and `data`, and valid paging parameters are ignored.
func (r *ModelService) ListPaginated(ctx context.Context, query ModelListParams, opts ...option.RequestOption) (res *pagination.ConversationCursorPage[Model], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "models"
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

// Lists the models available to your organization.
//
// When pagination is enabled, the response includes `first_id`, `last_id`, and
// `has_more`. When pagination is disabled, the full list is returned with only
// `object` and `data`, and valid paging parameters are ignored.
func (r *ModelService) ListPaginatedAutoPaging(ctx context.Context, query ModelListParams, opts ...option.RequestOption) *pagination.ConversationCursorPageAutoPager[Model] {
	return pagination.NewConversationCursorPageAutoPager(r.ListPaginated(ctx, query, opts...))
}

// List returns all results, fetching additional pages when needed.
// RawJSON describes the first response. Use ListPaginated for individual pages.
func (r *ModelService) List(ctx context.Context, opts ...option.RequestOption) (res *pagination.Page[Model], err error) {
	page, err := r.ListPaginated(ctx, ModelListParams{}, opts...)
	if err != nil || page == nil {
		return nil, err
	}
	// Preserve the original page's object and JSON metadata.
	res = new(pagination.Page[Model])
	if err = res.UnmarshalJSON([]byte(page.RawJSON())); err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	for page.HasMore {
		if page.LastID == "" || seen[page.LastID] {
			return nil, errors.New("pagination: missing or repeated cursor")
		}
		seen[page.LastID] = true
		page, err = page.GetNextPage()
		if err != nil {
			return nil, err
		}
		if page == nil {
			return nil, errors.New("pagination: missing next page")
		}
		res.Data = append(res.Data, page.Data...)
	}
	return res, nil
}

// ListAutoPaging fetches additional pages as the caller advances.
func (r *ModelService) ListAutoPaging(ctx context.Context, opts ...option.RequestOption) *pagination.PageAutoPager[Model] {
	return r.ListPaginatedAutoPaging(ctx, ModelListParams{}, opts...).AsPageAutoPager()
}

// Delete a fine-tuned model. You must have the Owner role in your organization to
// delete a model.
func (r *ModelService) Delete(ctx context.Context, model string, opts ...option.RequestOption) (res *ModelDeleted, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if model == "" {
		err = errors.New("missing required model parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("models/%s", model)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Describes an OpenAI model offering that can be used with the API.
type Model struct {
	// The model identifier, which can be referenced in the API endpoints.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) when the model was created.
	Created int64 `json:"created" api:"required" format:"unixtime"`
	// The object type, which is always "model".
	Object constant.Model `json:"object" default:"model"`
	// The organization that owns the model.
	OwnedBy string `json:"owned_by" api:"required"`
	// The date when the model will shut down, or null if not announced.
	ShutdownDate time.Time `json:"shutdown_date" api:"nullable" format:"date"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Created      respjson.Field
		Object       respjson.Field
		OwnedBy      respjson.Field
		ShutdownDate respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Model) RawJSON() string { return r.JSON.raw }
func (r *Model) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ModelDeleted struct {
	ID      string `json:"id" api:"required"`
	Deleted bool   `json:"deleted" api:"required"`
	Object  string `json:"object" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Deleted     respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ModelDeleted) RawJSON() string { return r.JSON.raw }
func (r *ModelDeleted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ModelListParams struct {
	// Pass the previous page's last_id to continue when has_more is true. Each request
	// uses the current catalog and permissions. If the model is no longer visible, the
	// request returns a 400 error. Omit after to restart from the beginning.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Maximum number of models to return. Defaults to 10,000.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Sort by creation time. Use `desc` for newest first (the default) or `asc` for
	// oldest first. Exact ties are ordered by model ID in the same direction. Keep the
	// same order when continuing.
	//
	// Any of "asc", "desc".
	Order ModelListParamsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ModelListParams]'s query parameters as `url.Values`.
func (r ModelListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Sort by creation time. Use `desc` for newest first (the default) or `asc` for
// oldest first. Exact ties are ordered by model ID in the same direction. Keep the
// same order when continuing.
type ModelListParamsOrder string

const (
	ModelListParamsOrderAsc  ModelListParamsOrder = "asc"
	ModelListParamsOrderDesc ModelListParamsOrder = "desc"
)
