// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"bytes"
	"context"
	"encoding/json"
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

// AdminOrganizationService contains methods and other services that help with
// interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationService] method instead.
type AdminOrganizationService struct {
	Options []option.RequestOption
	// List user actions and configuration changes within this organization.
	AuditLogs                 AdminOrganizationAuditLogService
	AdminAPIKeys              AdminOrganizationAdminAPIKeyService
	Usage                     AdminOrganizationUsageService
	Invites                   AdminOrganizationInviteService
	Users                     AdminOrganizationUserService
	Groups                    AdminOrganizationGroupService
	Roles                     AdminOrganizationRoleService
	DataRetention             AdminOrganizationDataRetentionService
	WorkloadIdentityProviders AdminOrganizationWorkloadIdentityProviderService
	ExternalStorage           AdminOrganizationExternalStorageService
	SpendLimit                AdminOrganizationSpendLimitService
	SpendAlerts               AdminOrganizationSpendAlertService
	Certificates              AdminOrganizationCertificateService
	Projects                  AdminOrganizationProjectService
	ExternalKeys              AdminOrganizationExternalKeyService
	Health                    AdminOrganizationHealthService
	TextWatermarking          AdminOrganizationTextWatermarkingService
	APIKeyExpiryPolicy        AdminOrganizationAPIKeyExpiryPolicyService
	Webhooks                  AdminOrganizationWebhookService
}

// NewAdminOrganizationService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAdminOrganizationService(opts ...option.RequestOption) (r AdminOrganizationService) {
	r = AdminOrganizationService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.AuditLogs = NewAdminOrganizationAuditLogService(opts...)
	r.AdminAPIKeys = NewAdminOrganizationAdminAPIKeyService(opts...)
	r.Usage = NewAdminOrganizationUsageService(opts...)
	r.Invites = NewAdminOrganizationInviteService(opts...)
	r.Users = NewAdminOrganizationUserService(opts...)
	r.Groups = NewAdminOrganizationGroupService(opts...)
	r.Roles = NewAdminOrganizationRoleService(opts...)
	r.DataRetention = NewAdminOrganizationDataRetentionService(opts...)
	r.WorkloadIdentityProviders = NewAdminOrganizationWorkloadIdentityProviderService(opts...)
	r.ExternalStorage = NewAdminOrganizationExternalStorageService(opts...)
	r.SpendLimit = NewAdminOrganizationSpendLimitService(opts...)
	r.SpendAlerts = NewAdminOrganizationSpendAlertService(opts...)
	r.Certificates = NewAdminOrganizationCertificateService(opts...)
	r.Projects = NewAdminOrganizationProjectService(opts...)
	r.ExternalKeys = NewAdminOrganizationExternalKeyService(opts...)
	r.Health = NewAdminOrganizationHealthService(opts...)
	r.TextWatermarking = NewAdminOrganizationTextWatermarkingService(opts...)
	r.APIKeyExpiryPolicy = NewAdminOrganizationAPIKeyExpiryPolicyService(opts...)
	r.Webhooks = NewAdminOrganizationWebhookService(opts...)
	return
}

// Retrieve the organization bound to the Admin API key. Requires
// organization.read.
func (r *AdminOrganizationService) Get(ctx context.Context, opts ...option.RequestOption) (res *OrganizationProfile, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update the organization bound to the Admin API key. Requires organization.write.
func (r *AdminOrganizationService) Update(ctx context.Context, body AdminOrganizationUpdateParams, opts ...option.RequestOption) (res *OrganizationProfile, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization"
	opts = append(opts, requestconfig.RequestOptionFunc(func(cfg *requestconfig.RequestConfig) error {
		encodedBody, buffered := cfg.Body.(*bytes.Buffer)
		if !buffered || cfg.Request.Body != nil {
			return nil
		}
		var requestFields map[string]json.RawMessage
		if decodeErr := json.Unmarshal(encodedBody.Bytes(), &requestFields); decodeErr != nil {
			return decodeErr
		}
		if !((len(requestFields["title"]) != 0 && string(requestFields["title"]) != "null") || (len(requestFields["description"]) != 0 && string(requestFields["description"]) != "null")) {
			return errors.New("the request body requires title or description")
		}
		return nil
	}))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve the organization policy for creating new project-attached keys.
func (r *AdminOrganizationService) GetAPIKeySettings(ctx context.Context, opts ...option.RequestOption) (res *OrganizationAPIKeySettings, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/api_key_settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieve the enabled tiers for the organization bound to the Admin API key.
func (r *AdminOrganizationService) GetServiceTierSettings(ctx context.Context, opts ...option.RequestOption) (res *OrganizationServiceTierSettings, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/service_tier_settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update which project-attached keys can be created. Requires organization.read
// and organization.write. Omitted key types retain their current policy.
func (r *AdminOrganizationService) UpdateAPIKeySettings(ctx context.Context, body AdminOrganizationUpdateAPIKeySettingsParams, opts ...option.RequestOption) (res *OrganizationAPIKeySettings, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/api_key_settings"
	opts = append(opts, requestconfig.RequestOptionFunc(func(cfg *requestconfig.RequestConfig) error {
		encodedBody, buffered := cfg.Body.(*bytes.Buffer)
		if !buffered || cfg.Request.Body != nil {
			return nil
		}
		var requestFields map[string]json.RawMessage
		if decodeErr := json.Unmarshal(encodedBody.Bytes(), &requestFields); decodeErr != nil {
			return decodeErr
		}
		var requestFields0_0 map[string]json.RawMessage
		if len(requestFields["creation"]) != 0 {
			if nestedDecodeErr := json.Unmarshal(requestFields["creation"], &requestFields0_0); nestedDecodeErr != nil {
				return nestedDecodeErr
			}
		}
		if !((len(requestFields0_0["user_owned_project_keys"]) != 0 && string(requestFields0_0["user_owned_project_keys"]) != "null") || (len(requestFields0_0["service_account_keys"]) != 0 && string(requestFields0_0["service_account_keys"]) != "null")) {
			return errors.New("the request body requires user_owned_project_keys or service_account_keys")
		}
		return nil
	}))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Choose which service tiers requests in this organization can use. Requires
// organization.read and organization.write. See
// [`service_tier` in the Responses API](https://developers.openai.com/api/reference/resources/responses/methods/create).
func (r *AdminOrganizationService) UpdateServiceTierSettings(ctx context.Context, body AdminOrganizationUpdateServiceTierSettingsParams, opts ...option.RequestOption) (res *OrganizationServiceTierSettings, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/service_tier_settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type OrganizationProfile struct {
	// The public organization ID.
	ID          string `json:"id" api:"required"`
	CreatedAt   int64  `json:"created_at" api:"required" format:"unixtime"`
	Description string `json:"description" api:"required"`
	// The organization slug.
	Name     string                `json:"name" api:"required"`
	Object   constant.Organization `json:"object" default:"organization"`
	Personal bool                  `json:"personal" api:"required"`
	// The organization display name.
	Title string `json:"title" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Description respjson.Field
		Name        respjson.Field
		Object      respjson.Field
		Personal    respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationProfile) RawJSON() string { return r.JSON.raw }
func (r *OrganizationProfile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationUpdateParams struct {
	// Organization description. Send an empty string to clear it.
	Description param.Opt[string] `json:"description,omitzero"`
	// Organization display name, with at least one non-whitespace character.
	Title param.Opt[string] `json:"title,omitzero"`
	paramObj
}

func (r AdminOrganizationUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationUpdateAPIKeySettingsParams struct {
	Creation AdminOrganizationUpdateAPIKeySettingsParamsCreation `json:"creation" api:"required"`
	paramObj
}

func (r AdminOrganizationUpdateAPIKeySettingsParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationUpdateAPIKeySettingsParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationUpdateAPIKeySettingsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationUpdateAPIKeySettingsParamsCreation struct {
	ServiceAccountKeys   AdminOrganizationUpdateAPIKeySettingsParamsCreationServiceAccountKeys   `json:"service_account_keys,omitzero"`
	UserOwnedProjectKeys AdminOrganizationUpdateAPIKeySettingsParamsCreationUserOwnedProjectKeys `json:"user_owned_project_keys,omitzero"`
	paramObj
}

func (r AdminOrganizationUpdateAPIKeySettingsParamsCreation) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationUpdateAPIKeySettingsParamsCreation
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationUpdateAPIKeySettingsParamsCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Allowed is required.
type AdminOrganizationUpdateAPIKeySettingsParamsCreationServiceAccountKeys struct {
	// Whether new keys of this type can be created.
	Allowed param.Opt[bool] `json:"allowed,omitzero" api:"required"`
	paramObj
}

func (r AdminOrganizationUpdateAPIKeySettingsParamsCreationServiceAccountKeys) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationUpdateAPIKeySettingsParamsCreationServiceAccountKeys
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationUpdateAPIKeySettingsParamsCreationServiceAccountKeys) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Allowed is required.
type AdminOrganizationUpdateAPIKeySettingsParamsCreationUserOwnedProjectKeys struct {
	// Whether new keys of this type can be created.
	Allowed param.Opt[bool] `json:"allowed,omitzero" api:"required"`
	paramObj
}

func (r AdminOrganizationUpdateAPIKeySettingsParamsCreationUserOwnedProjectKeys) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationUpdateAPIKeySettingsParamsCreationUserOwnedProjectKeys
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationUpdateAPIKeySettingsParamsCreationUserOwnedProjectKeys) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationUpdateServiceTierSettingsParams struct {
	// Additional service tiers that requests in this organization can use. Use `"all"`
	// to allow current and future tiers, or `[]` to allow only Standard. Project
	// settings and tier eligibility still apply.
	EnabledTiers AdminOrganizationUpdateServiceTierSettingsParamsEnabledTiersUnion `json:"enabled_tiers,omitzero" api:"required"`
	paramObj
}

func (r AdminOrganizationUpdateServiceTierSettingsParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationUpdateServiceTierSettingsParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationUpdateServiceTierSettingsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AdminOrganizationUpdateServiceTierSettingsParamsEnabledTiersUnion struct {
	// Construct this variant with constant.ValueOf[constant.All]()
	OfAll                             constant.All                 `json:",omitzero,inline"`
	OfProjectOptionalServiceTierArray []ProjectOptionalServiceTier `json:",omitzero,inline"`
	paramUnion
}

func (u AdminOrganizationUpdateServiceTierSettingsParamsEnabledTiersUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfAll, u.OfProjectOptionalServiceTierArray)
}
func (u *AdminOrganizationUpdateServiceTierSettingsParamsEnabledTiersUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}
