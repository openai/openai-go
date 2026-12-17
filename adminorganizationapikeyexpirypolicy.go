// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"net/http"
	"slices"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

// AdminOrganizationAPIKeyExpiryPolicyService contains methods and other services
// that help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationAPIKeyExpiryPolicyService] method instead.
type AdminOrganizationAPIKeyExpiryPolicyService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationAPIKeyExpiryPolicyService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewAdminOrganizationAPIKeyExpiryPolicyService(opts ...option.RequestOption) (r AdminOrganizationAPIKeyExpiryPolicyService) {
	r = AdminOrganizationAPIKeyExpiryPolicyService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Retrieve the organization's API key expiry policy. A null maximum means the
// organization does not require expiration. Individual projects can set a stricter
// limit.
func (r *AdminOrganizationAPIKeyExpiryPolicyService) Get(ctx context.Context, opts ...option.RequestOption) (res *OrganizationAPIKeyExpiryPolicy, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/api_key_expiry_policy"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type OrganizationAPIKeyExpiryPolicy struct {
	// When you create a key or update its expiration, the key must expire within this
	// many seconds. If null, this policy does not require expiration. Changing the
	// limit does not change existing expiration dates.
	MaxExpirySeconds int64                                   `json:"max_expiry_seconds" api:"required"`
	Object           constant.OrganizationAPIKeyExpiryPolicy `json:"object" default:"organization.api_key_expiry_policy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MaxExpirySeconds respjson.Field
		Object           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationAPIKeyExpiryPolicy) RawJSON() string { return r.JSON.raw }
func (r *OrganizationAPIKeyExpiryPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
