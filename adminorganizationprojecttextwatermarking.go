// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

// AdminOrganizationProjectTextWatermarkingService contains methods and other
// services that help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationProjectTextWatermarkingService] method instead.
type AdminOrganizationProjectTextWatermarkingService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationProjectTextWatermarkingService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewAdminOrganizationProjectTextWatermarkingService(opts ...option.RequestOption) (r AdminOrganizationProjectTextWatermarkingService) {
	r = AdminOrganizationProjectTextWatermarkingService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Get a project's effective text watermarking model selection. If the project
// cannot see all selected fine-tuned models, the read fails with HTTP 409 and
// `error.code` set to `text_watermarking_selection_incomplete`. Restore access to
// read the full list. The saved selection stays intact. Available only to
// organizations enabled for text watermarking. Otherwise, returns HTTP 403 with
// code text_watermarking_unavailable, even with a valid Admin API key.
func (r *AdminOrganizationProjectTextWatermarkingService) Get(ctx context.Context, projectID string, opts ...option.RequestOption) (res *ProjectTextWatermarking, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/text_watermarking", projectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Replace a project's text watermarking selection or restore the organization
// default. The bare model ID covers every `service_tier` except `ultrafast`,
// including `default`, `flex`, `fast`, and `priority`. For `auto`, the resolved
// tier determines the selection. To enable both regular and ultrafast requests
// where supported, send
// `{"enabled_model_ids": ["gpt-6.2-sol", "gpt-6.2-sol (ultrafast)"]}`. Use the
// suffix only in watermarking settings. Keep the bare model ID in generation
// requests. An empty object reads the current settings without changing them. If
// the project cannot see all selected fine-tuned models, the read fails with HTTP
// 409 and `error.code` set to `text_watermarking_selection_incomplete`. Restore
// access to read the full list. The saved selection stays intact. A concurrent
// write can also return HTTP 409 with a null error code. In that case, read the
// latest settings and retry. Available only to organizations enabled for text
// watermarking. Otherwise, returns HTTP 403 with code
// text_watermarking_unavailable, even with a valid Admin API key.
func (r *AdminOrganizationProjectTextWatermarkingService) Update(ctx context.Context, projectID string, body AdminOrganizationProjectTextWatermarkingUpdateParams, opts ...option.RequestOption) (res *ProjectTextWatermarking, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/text_watermarking", projectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type ProjectTextWatermarking struct {
	EnabledModelIDs []string                         `json:"enabled_model_ids" api:"required"`
	Object          constant.ProjectTextWatermarking `json:"object" default:"project.text_watermarking"`
	// Any of "organization_default", "project_override".
	Source ProjectTextWatermarkingSource `json:"source" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EnabledModelIDs respjson.Field
		Object          respjson.Field
		Source          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProjectTextWatermarking) RawJSON() string { return r.JSON.raw }
func (r *ProjectTextWatermarking) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ProjectTextWatermarkingSource string

const (
	ProjectTextWatermarkingSourceOrganizationDefault ProjectTextWatermarkingSource = "organization_default"
	ProjectTextWatermarkingSourceProjectOverride     ProjectTextWatermarkingSource = "project_override"
)

type AdminOrganizationProjectTextWatermarkingUpdateParams struct {
	// Replace the selected model IDs. An empty list disables watermarking. Accepts at
	// most 100 distinct model IDs; duplicates are ignored.
	EnabledModelIDs []string `json:"enabled_model_ids,omitzero"`
	// Use organization_default to restore inheritance without enabled_model_ids. Use
	// project_override with enabled_model_ids to create an override. A model list
	// without source also creates an override.
	//
	// Any of "organization_default", "project_override".
	Source AdminOrganizationProjectTextWatermarkingUpdateParamsSource `json:"source,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectTextWatermarkingUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectTextWatermarkingUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectTextWatermarkingUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Use organization_default to restore inheritance without enabled_model_ids. Use
// project_override with enabled_model_ids to create an override. A model list
// without source also creates an override.
type AdminOrganizationProjectTextWatermarkingUpdateParamsSource string

const (
	AdminOrganizationProjectTextWatermarkingUpdateParamsSourceOrganizationDefault AdminOrganizationProjectTextWatermarkingUpdateParamsSource = "organization_default"
	AdminOrganizationProjectTextWatermarkingUpdateParamsSourceProjectOverride     AdminOrganizationProjectTextWatermarkingUpdateParamsSource = "project_override"
)
