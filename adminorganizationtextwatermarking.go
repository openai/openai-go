// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"net/http"
	"slices"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

// AdminOrganizationTextWatermarkingService contains methods and other services
// that help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationTextWatermarkingService] method instead.
type AdminOrganizationTextWatermarkingService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationTextWatermarkingService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewAdminOrganizationTextWatermarkingService(opts ...option.RequestOption) (r AdminOrganizationTextWatermarkingService) {
	r = AdminOrganizationTextWatermarkingService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Get the organization's default text watermarking model selection. Available only
// to organizations enabled for text watermarking. Otherwise, returns HTTP 403 with
// code text_watermarking_unavailable, even with a valid Admin API key.
func (r *AdminOrganizationTextWatermarkingService) Get(ctx context.Context, opts ...option.RequestOption) (res *OrganizationTextWatermarking, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/text_watermarking"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Replace the organization's default text watermarking model selection. The bare
// model ID covers every `service_tier` except `ultrafast`, including `default`,
// `flex`, `fast`, and `priority`. For `auto`, the resolved tier determines the
// selection. To enable both regular and ultrafast requests where supported, send
// `{"enabled_model_ids": ["gpt-6.2-sol", "gpt-6.2-sol (ultrafast)"]}`. Use the
// suffix only in watermarking settings. Keep the bare model ID in generation
// requests. Available only to organizations enabled for text watermarking.
// Otherwise, returns HTTP 403 with code text_watermarking_unavailable, even with a
// valid Admin API key.
func (r *AdminOrganizationTextWatermarkingService) Update(ctx context.Context, body AdminOrganizationTextWatermarkingUpdateParams, opts ...option.RequestOption) (res *OrganizationTextWatermarking, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/text_watermarking"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type OrganizationTextWatermarking struct {
	EnabledModelIDs []string                              `json:"enabled_model_ids" api:"required"`
	Object          constant.OrganizationTextWatermarking `json:"object" default:"organization.text_watermarking"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EnabledModelIDs respjson.Field
		Object          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationTextWatermarking) RawJSON() string { return r.JSON.raw }
func (r *OrganizationTextWatermarking) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationTextWatermarkingUpdateParams struct {
	// Replace the selected model IDs. An empty list disables watermarking. Accepts at
	// most 100 distinct model IDs; duplicates are ignored.
	EnabledModelIDs []string `json:"enabled_model_ids,omitzero"`
	paramObj
}

func (r AdminOrganizationTextWatermarkingUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationTextWatermarkingUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationTextWatermarkingUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
