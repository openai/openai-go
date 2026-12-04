// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

type OrganizationAPIKeySettings struct {
	// Null when governance is unavailable.
	Creation OrganizationAPIKeySettingsCreation  `json:"creation" api:"required"`
	Object   constant.OrganizationAPIKeySettings `json:"object" default:"organization.api_key_settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Creation    respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationAPIKeySettings) RawJSON() string { return r.JSON.raw }
func (r *OrganizationAPIKeySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Null when governance is unavailable.
type OrganizationAPIKeySettingsCreation struct {
	ServiceAccountKeys   OrganizationAPIKeySettingsCreationServiceAccountKeys   `json:"service_account_keys" api:"required"`
	UserOwnedProjectKeys OrganizationAPIKeySettingsCreationUserOwnedProjectKeys `json:"user_owned_project_keys" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ServiceAccountKeys   respjson.Field
		UserOwnedProjectKeys respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationAPIKeySettingsCreation) RawJSON() string { return r.JSON.raw }
func (r *OrganizationAPIKeySettingsCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationAPIKeySettingsCreationServiceAccountKeys struct {
	// Whether new keys of this type can be created.
	Allowed bool `json:"allowed" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Allowed     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationAPIKeySettingsCreationServiceAccountKeys) RawJSON() string { return r.JSON.raw }
func (r *OrganizationAPIKeySettingsCreationServiceAccountKeys) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationAPIKeySettingsCreationUserOwnedProjectKeys struct {
	// Whether new keys of this type can be created.
	Allowed bool `json:"allowed" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Allowed     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationAPIKeySettingsCreationUserOwnedProjectKeys) RawJSON() string { return r.JSON.raw }
func (r *OrganizationAPIKeySettingsCreationUserOwnedProjectKeys) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
