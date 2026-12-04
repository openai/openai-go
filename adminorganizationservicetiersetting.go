// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"encoding/json"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

type OrganizationServiceTierSettings struct {
	// Additional service tiers that requests in this organization can use. Use `"all"`
	// to allow current and future tiers, or `[]` to allow only Standard. Project
	// settings and tier eligibility still apply.
	EnabledTiers OrganizationServiceTierSettingsEnabledTiersUnion `json:"enabled_tiers" api:"required"`
	Object       constant.OrganizationServiceTierSettings         `json:"object" default:"organization.service_tier_settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EnabledTiers respjson.Field
		Object       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationServiceTierSettings) RawJSON() string { return r.JSON.raw }
func (r *OrganizationServiceTierSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OrganizationServiceTierSettingsEnabledTiersUnion contains all possible
// properties and values from [constant.All], [[]ProjectOptionalServiceTier].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfAll OfOrganizationServiceTierSettingsEnabledTiers]
type OrganizationServiceTierSettingsEnabledTiersUnion struct {
	// This field will be present if the value is a [constant.All] instead of an
	// object.
	OfAll constant.All `json:",inline"`
	// This field will be present if the value is a [[]ProjectOptionalServiceTier]
	// instead of an object.
	OfOrganizationServiceTierSettingsEnabledTiers []ProjectOptionalServiceTier `json:",inline"`
	JSON                                          struct {
		OfAll                                         respjson.Field
		OfOrganizationServiceTierSettingsEnabledTiers respjson.Field
		raw                                           string
	} `json:"-"`
}

func (u OrganizationServiceTierSettingsEnabledTiersUnion) AsAll() (v constant.All) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OrganizationServiceTierSettingsEnabledTiersUnion) AsOrganizationServiceTierSettingsEnabledTiers() (v []ProjectOptionalServiceTier) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OrganizationServiceTierSettingsEnabledTiersUnion) RawJSON() string { return u.JSON.raw }

func (r *OrganizationServiceTierSettingsEnabledTiersUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
