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
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

// AdminOrganizationProjectAPIKeyExpiryPolicyService contains methods and other
// services that help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationProjectAPIKeyExpiryPolicyService] method instead.
type AdminOrganizationProjectAPIKeyExpiryPolicyService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationProjectAPIKeyExpiryPolicyService generates a new service
// that applies the given options to each request. These options are applied after
// the parent client's options (if there is one), and before any request-specific
// options.
func NewAdminOrganizationProjectAPIKeyExpiryPolicyService(opts ...option.RequestOption) (r AdminOrganizationProjectAPIKeyExpiryPolicyService) {
	r = AdminOrganizationProjectAPIKeyExpiryPolicyService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Retrieve the project's saved API key expiry limit and the effective limit. The
// shorter limit applies. If only one limit is set, it applies. When the limits are
// equal, `effective_max_expiry_seconds.source` is `project`. If
// `effective_max_expiry_seconds` is null, expiration is optional.
func (r *AdminOrganizationProjectAPIKeyExpiryPolicyService) Get(ctx context.Context, projectID string, opts ...option.RequestOption) (res *ProjectAPIKeyExpiryPolicy, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/api_key_expiry_policy", projectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type ProjectAPIKeyExpiryPolicy struct {
	// The shortest configured limit and its source. Null when expiration is optional.
	EffectiveMaxExpirySeconds ProjectAPIKeyExpiryPolicyEffectiveMaxExpirySeconds `json:"effective_max_expiry_seconds" api:"required"`
	// The project's saved limit in seconds, even if the organization sets a shorter
	// limit. This value is null if the project has no limit or expiry policies are
	// disabled.
	MaxExpirySeconds int64                              `json:"max_expiry_seconds" api:"required"`
	Object           constant.ProjectAPIKeyExpiryPolicy `json:"object" default:"project.api_key_expiry_policy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EffectiveMaxExpirySeconds respjson.Field
		MaxExpirySeconds          respjson.Field
		Object                    respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProjectAPIKeyExpiryPolicy) RawJSON() string { return r.JSON.raw }
func (r *ProjectAPIKeyExpiryPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The shortest configured limit and its source. Null when expiration is optional.
type ProjectAPIKeyExpiryPolicyEffectiveMaxExpirySeconds struct {
	// The scope that sets the effective limit. If the limits are equal, the source is
	// `project`.
	//
	// Any of "organization", "project".
	Source string `json:"source" api:"required"`
	// A key must expire within this many seconds of creation or its latest expiration
	// update. Changing the limit leaves existing expiration dates unchanged.
	Value int64 `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Source      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProjectAPIKeyExpiryPolicyEffectiveMaxExpirySeconds) RawJSON() string { return r.JSON.raw }
func (r *ProjectAPIKeyExpiryPolicyEffectiveMaxExpirySeconds) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
