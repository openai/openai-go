// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"encoding/json"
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
	"github.com/openai/openai-go/v4/shared/constant"
)

// AdminOrganizationHealthAlertRuleService contains methods and other services that
// help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationHealthAlertRuleService] method instead.
type AdminOrganizationHealthAlertRuleService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationHealthAlertRuleService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewAdminOrganizationHealthAlertRuleService(opts ...option.RequestOption) (r AdminOrganizationHealthAlertRuleService) {
	r = AdminOrganizationHealthAlertRuleService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Create an organization-owned health alert rule.
func (r *AdminOrganizationHealthAlertRuleService) New(ctx context.Context, body AdminOrganizationHealthAlertRuleNewParams, opts ...option.RequestOption) (res *HealthAlertRule, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/health/alert_rules"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve the current configuration of an organization-owned health alert rule.
func (r *AdminOrganizationHealthAlertRuleService) Get(ctx context.Context, alertRuleID string, opts ...option.RequestOption) (res *HealthAlertRule, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if alertRuleID == "" {
		err = errors.New("missing required alert_rule_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/health/alert_rules/%s", alertRuleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update an organization-owned health alert rule using its current version.
// Omitted fields are preserved.
func (r *AdminOrganizationHealthAlertRuleService) Update(ctx context.Context, alertRuleID string, body AdminOrganizationHealthAlertRuleUpdateParams, opts ...option.RequestOption) (res *HealthAlertRule, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if alertRuleID == "" {
		err = errors.New("missing required alert_rule_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/health/alert_rules/%s", alertRuleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List organization-owned health alert rules. Follow next even when a page has no
// data.
func (r *AdminOrganizationHealthAlertRuleService) List(ctx context.Context, query AdminOrganizationHealthAlertRuleListParams, opts ...option.RequestOption) (res *pagination.TokenPage[HealthAlertRule], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "organization/health/alert_rules"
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

// List organization-owned health alert rules. Follow next even when a page has no
// data.
func (r *AdminOrganizationHealthAlertRuleService) ListAutoPaging(ctx context.Context, query AdminOrganizationHealthAlertRuleListParams, opts ...option.RequestOption) *pagination.TokenPageAutoPager[HealthAlertRule] {
	return pagination.NewTokenPageAutoPager(r.List(ctx, query, opts...))
}

// Delete an organization-owned health alert rule using its current version.
func (r *AdminOrganizationHealthAlertRuleService) Delete(ctx context.Context, alertRuleID string, body AdminOrganizationHealthAlertRuleDeleteParams, opts ...option.RequestOption) (res *DeletedHealthAlertRule, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if alertRuleID == "" {
		err = errors.New("missing required alert_rule_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/health/alert_rules/%s", alertRuleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

type DeletedHealthAlertRule struct {
	ID      string                          `json:"id" api:"required"`
	Deleted bool                            `json:"deleted" api:"required"`
	Object  constant.HealthAlertRuleDeleted `json:"object" default:"health.alert_rule.deleted"`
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
func (r DeletedHealthAlertRule) RawJSON() string { return r.JSON.raw }
func (r *DeletedHealthAlertRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRule struct {
	ID             string                        `json:"id" api:"required"`
	Condition      HealthAlertRuleConditionUnion `json:"condition" api:"required"`
	CreatedAt      int64                         `json:"created_at" api:"required"`
	Enabled        bool                          `json:"enabled" api:"required"`
	Filters        HealthAlertRuleFilters        `json:"filters" api:"required"`
	Name           string                        `json:"name" api:"required"`
	Notifications  HealthAlertRuleNotifications  `json:"notifications" api:"required"`
	Object         constant.HealthAlertRule      `json:"object" default:"health.alert_rule"`
	OrganizationID string                        `json:"organization_id" api:"required"`
	UpdatedAt      int64                         `json:"updated_at" api:"required"`
	Version        int64                         `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		Condition      respjson.Field
		CreatedAt      respjson.Field
		Enabled        respjson.Field
		Filters        respjson.Field
		Name           respjson.Field
		Notifications  respjson.Field
		Object         respjson.Field
		OrganizationID respjson.Field
		UpdatedAt      respjson.Field
		Version        respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRule) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// HealthAlertRuleConditionUnion contains all possible properties and values from
// [HealthAlertRuleConditionErrorRate],
// [HealthAlertRuleConditionPromptCacheHitRate],
// [HealthAlertRuleConditionRateLimitUtilization],
// [HealthAlertRuleConditionServiceTierFallbackRate].
//
// Use the [HealthAlertRuleConditionUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type HealthAlertRuleConditionUnion struct {
	// This field is from variant [HealthAlertRuleConditionErrorRate].
	StatusClass string `json:"status_class"`
	// This field is from variant [HealthAlertRuleConditionErrorRate].
	StatusCodes []int64 `json:"status_codes"`
	Threshold   float64 `json:"threshold"`
	// Any of "error_rate", "prompt_cache_hit_rate", "rate_limit_utilization",
	// "service_tier_fallback_rate".
	Type string `json:"type"`
	// This field is from variant [HealthAlertRuleConditionErrorRate].
	WindowSeconds int64 `json:"window_seconds"`
	// This field is from variant [HealthAlertRuleConditionRateLimitUtilization].
	ConsecutiveMinutes int64 `json:"consecutive_minutes"`
	// This field is from variant [HealthAlertRuleConditionRateLimitUtilization].
	Metric string `json:"metric"`
	// This field is from variant [HealthAlertRuleConditionServiceTierFallbackRate].
	SourceTier string `json:"source_tier"`
	JSON       struct {
		StatusClass        respjson.Field
		StatusCodes        respjson.Field
		Threshold          respjson.Field
		Type               respjson.Field
		WindowSeconds      respjson.Field
		ConsecutiveMinutes respjson.Field
		Metric             respjson.Field
		SourceTier         respjson.Field
		raw                string
	} `json:"-"`
}

// anyHealthAlertRuleCondition is implemented by each variant of
// [HealthAlertRuleConditionUnion] to add type safety for the return type of
// [HealthAlertRuleConditionUnion.AsAny]
type anyHealthAlertRuleCondition interface {
	implHealthAlertRuleConditionUnion()
}

func (HealthAlertRuleConditionErrorRate) implHealthAlertRuleConditionUnion()               {}
func (HealthAlertRuleConditionPromptCacheHitRate) implHealthAlertRuleConditionUnion()      {}
func (HealthAlertRuleConditionRateLimitUtilization) implHealthAlertRuleConditionUnion()    {}
func (HealthAlertRuleConditionServiceTierFallbackRate) implHealthAlertRuleConditionUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := HealthAlertRuleConditionUnion.AsAny().(type) {
//	case openai.HealthAlertRuleConditionErrorRate:
//	case openai.HealthAlertRuleConditionPromptCacheHitRate:
//	case openai.HealthAlertRuleConditionRateLimitUtilization:
//	case openai.HealthAlertRuleConditionServiceTierFallbackRate:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u HealthAlertRuleConditionUnion) AsAny() anyHealthAlertRuleCondition {
	switch u.Type {
	case "error_rate":
		return u.AsErrorRate()
	case "prompt_cache_hit_rate":
		return u.AsPromptCacheHitRate()
	case "rate_limit_utilization":
		return u.AsRateLimitUtilization()
	case "service_tier_fallback_rate":
		return u.AsServiceTierFallbackRate()
	}
	return nil
}

func (u HealthAlertRuleConditionUnion) AsErrorRate() (v HealthAlertRuleConditionErrorRate) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HealthAlertRuleConditionUnion) AsPromptCacheHitRate() (v HealthAlertRuleConditionPromptCacheHitRate) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HealthAlertRuleConditionUnion) AsRateLimitUtilization() (v HealthAlertRuleConditionRateLimitUtilization) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HealthAlertRuleConditionUnion) AsServiceTierFallbackRate() (v HealthAlertRuleConditionServiceTierFallbackRate) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u HealthAlertRuleConditionUnion) RawJSON() string { return u.JSON.raw }

func (r *HealthAlertRuleConditionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRuleConditionErrorRate struct {
	// Any of "all", "4xx", "5xx".
	StatusClass   string             `json:"status_class" api:"required"`
	StatusCodes   []int64            `json:"status_codes" api:"required"`
	Threshold     float64            `json:"threshold" api:"required"`
	Type          constant.ErrorRate `json:"type" default:"error_rate"`
	WindowSeconds int64              `json:"window_seconds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		StatusClass   respjson.Field
		StatusCodes   respjson.Field
		Threshold     respjson.Field
		Type          respjson.Field
		WindowSeconds respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRuleConditionErrorRate) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRuleConditionErrorRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRuleConditionPromptCacheHitRate struct {
	Threshold float64                     `json:"threshold" api:"required"`
	Type      constant.PromptCacheHitRate `json:"type" default:"prompt_cache_hit_rate"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Threshold   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRuleConditionPromptCacheHitRate) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRuleConditionPromptCacheHitRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRuleConditionRateLimitUtilization struct {
	ConsecutiveMinutes int64 `json:"consecutive_minutes" api:"required"`
	// Any of "rpm", "tpm".
	Metric    string                        `json:"metric" api:"required"`
	Threshold float64                       `json:"threshold" api:"required"`
	Type      constant.RateLimitUtilization `json:"type" default:"rate_limit_utilization"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConsecutiveMinutes respjson.Field
		Metric             respjson.Field
		Threshold          respjson.Field
		Type               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRuleConditionRateLimitUtilization) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRuleConditionRateLimitUtilization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRuleConditionServiceTierFallbackRate struct {
	// Any of "fast".
	SourceTier string                           `json:"source_tier" api:"required"`
	Threshold  float64                          `json:"threshold" api:"required"`
	Type       constant.ServiceTierFallbackRate `json:"type" default:"service_tier_fallback_rate"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SourceTier  respjson.Field
		Threshold   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRuleConditionServiceTierFallbackRate) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRuleConditionServiceTierFallbackRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRuleFilters struct {
	Models            []string `json:"models" api:"required"`
	ObservabilityTags []string `json:"observability_tags" api:"required"`
	ProjectIDs        []string `json:"project_ids" api:"required"`
	// Any of "default", "priority", "flex", "scale".
	ServiceTiers []string `json:"service_tiers" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Models            respjson.Field
		ObservabilityTags respjson.Field
		ProjectIDs        respjson.Field
		ServiceTiers      respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRuleFilters) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRuleFilters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRuleNotifications struct {
	Email   HealthAlertRuleNotificationsEmail   `json:"email" api:"required"`
	Webhook HealthAlertRuleNotificationsWebhook `json:"webhook" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email       respjson.Field
		Webhook     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRuleNotifications) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRuleNotifications) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRuleNotificationsEmail struct {
	Addresses     []string `json:"addresses" api:"required"`
	Enabled       bool     `json:"enabled" api:"required"`
	OrgOwners     bool     `json:"org_owners" api:"required"`
	ProjectOwners bool     `json:"project_owners" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Addresses     respjson.Field
		Enabled       respjson.Field
		OrgOwners     respjson.Field
		ProjectOwners respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRuleNotificationsEmail) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRuleNotificationsEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertRuleNotificationsWebhook struct {
	Enabled bool `json:"enabled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertRuleNotificationsWebhook) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertRuleNotificationsWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationHealthAlertRuleNewParams struct {
	Condition     AdminOrganizationHealthAlertRuleNewParamsConditionUnion `json:"condition,omitzero" api:"required"`
	Name          string                                                  `json:"name" api:"required"`
	Enabled       param.Opt[bool]                                         `json:"enabled,omitzero"`
	Filters       AdminOrganizationHealthAlertRuleNewParamsFilters        `json:"filters,omitzero"`
	Notifications AdminOrganizationHealthAlertRuleNewParamsNotifications  `json:"notifications,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AdminOrganizationHealthAlertRuleNewParamsConditionUnion struct {
	OfErrorRate               *AdminOrganizationHealthAlertRuleNewParamsConditionErrorRate               `json:",omitzero,inline"`
	OfPromptCacheHitRate      *AdminOrganizationHealthAlertRuleNewParamsConditionPromptCacheHitRate      `json:",omitzero,inline"`
	OfRateLimitUtilization    *AdminOrganizationHealthAlertRuleNewParamsConditionRateLimitUtilization    `json:",omitzero,inline"`
	OfServiceTierFallbackRate *AdminOrganizationHealthAlertRuleNewParamsConditionServiceTierFallbackRate `json:",omitzero,inline"`
	paramUnion
}

func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfErrorRate, u.OfPromptCacheHitRate, u.OfRateLimitUtilization, u.OfServiceTierFallbackRate)
}
func (u *AdminOrganizationHealthAlertRuleNewParamsConditionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) GetWindowSeconds() *int64 {
	if vt := u.OfErrorRate; vt != nil {
		return &vt.WindowSeconds
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) GetStatusClass() *string {
	if vt := u.OfErrorRate; vt != nil {
		return &vt.StatusClass
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) GetStatusCodes() []int64 {
	if vt := u.OfErrorRate; vt != nil {
		return vt.StatusCodes
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) GetMetric() *string {
	if vt := u.OfRateLimitUtilization; vt != nil {
		return &vt.Metric
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) GetConsecutiveMinutes() *int64 {
	if vt := u.OfRateLimitUtilization; vt != nil && vt.ConsecutiveMinutes.Valid() {
		return &vt.ConsecutiveMinutes.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) GetSourceTier() *string {
	if vt := u.OfServiceTierFallbackRate; vt != nil {
		return &vt.SourceTier
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) GetThreshold() *float64 {
	if vt := u.OfErrorRate; vt != nil {
		return (*float64)(&vt.Threshold)
	} else if vt := u.OfPromptCacheHitRate; vt != nil {
		return (*float64)(&vt.Threshold)
	} else if vt := u.OfRateLimitUtilization; vt != nil && vt.Threshold.Valid() {
		return &vt.Threshold.Value
	} else if vt := u.OfServiceTierFallbackRate; vt != nil {
		return (*float64)(&vt.Threshold)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleNewParamsConditionUnion) GetType() *string {
	if vt := u.OfErrorRate; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfPromptCacheHitRate; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfRateLimitUtilization; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfServiceTierFallbackRate; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[AdminOrganizationHealthAlertRuleNewParamsConditionUnion](
		"type",
		apijson.Discriminator[AdminOrganizationHealthAlertRuleNewParamsConditionErrorRate]("error_rate"),
		apijson.Discriminator[AdminOrganizationHealthAlertRuleNewParamsConditionPromptCacheHitRate]("prompt_cache_hit_rate"),
		apijson.Discriminator[AdminOrganizationHealthAlertRuleNewParamsConditionRateLimitUtilization]("rate_limit_utilization"),
		apijson.Discriminator[AdminOrganizationHealthAlertRuleNewParamsConditionServiceTierFallbackRate]("service_tier_fallback_rate"),
	)
}

// The properties Threshold, Type, WindowSeconds are required.
type AdminOrganizationHealthAlertRuleNewParamsConditionErrorRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// Evaluation window in seconds. Must be 300, 900, or 1800 (5, 15, or 30 minutes).
	WindowSeconds int64   `json:"window_seconds" api:"required"`
	StatusCodes   []int64 `json:"status_codes,omitzero"`
	// Any of "all", "4xx", "5xx".
	StatusClass string `json:"status_class,omitzero"`
	// This field can be elided, and will marshal its zero value as "error_rate".
	Type constant.ErrorRate `json:"type" default:"error_rate"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParamsConditionErrorRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParamsConditionErrorRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParamsConditionErrorRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationHealthAlertRuleNewParamsConditionErrorRate](
		"status_class", "all", "4xx", "5xx",
	)
}

// The properties Threshold, Type are required.
type AdminOrganizationHealthAlertRuleNewParamsConditionPromptCacheHitRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "prompt_cache_hit_rate".
	Type constant.PromptCacheHitRate `json:"type" default:"prompt_cache_hit_rate"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParamsConditionPromptCacheHitRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParamsConditionPromptCacheHitRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParamsConditionPromptCacheHitRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Metric, Type are required.
type AdminOrganizationHealthAlertRuleNewParamsConditionRateLimitUtilization struct {
	// Any of "rpm", "tpm".
	Metric             string             `json:"metric,omitzero" api:"required"`
	ConsecutiveMinutes param.Opt[int64]   `json:"consecutive_minutes,omitzero"`
	Threshold          param.Opt[float64] `json:"threshold,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "rate_limit_utilization".
	Type constant.RateLimitUtilization `json:"type" default:"rate_limit_utilization"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParamsConditionRateLimitUtilization) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParamsConditionRateLimitUtilization
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParamsConditionRateLimitUtilization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationHealthAlertRuleNewParamsConditionRateLimitUtilization](
		"metric", "rpm", "tpm",
	)
}

// The properties Threshold, Type are required.
type AdminOrganizationHealthAlertRuleNewParamsConditionServiceTierFallbackRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// Any of "fast".
	SourceTier string `json:"source_tier,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "service_tier_fallback_rate".
	Type constant.ServiceTierFallbackRate `json:"type" default:"service_tier_fallback_rate"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParamsConditionServiceTierFallbackRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParamsConditionServiceTierFallbackRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParamsConditionServiceTierFallbackRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationHealthAlertRuleNewParamsConditionServiceTierFallbackRate](
		"source_tier", "fast",
	)
}

type AdminOrganizationHealthAlertRuleNewParamsFilters struct {
	Models     []string `json:"models,omitzero"`
	ProjectIDs []string `json:"project_ids,omitzero"`
	// Any of "default", "priority", "flex", "scale".
	ServiceTiers      []string `json:"service_tiers,omitzero"`
	ObservabilityTags []string `json:"observability_tags,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParamsFilters) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParamsFilters
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParamsFilters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationHealthAlertRuleNewParamsNotifications struct {
	Email   AdminOrganizationHealthAlertRuleNewParamsNotificationsEmail   `json:"email,omitzero"`
	Webhook AdminOrganizationHealthAlertRuleNewParamsNotificationsWebhook `json:"webhook,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParamsNotifications) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParamsNotifications
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParamsNotifications) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationHealthAlertRuleNewParamsNotificationsEmail struct {
	Enabled       param.Opt[bool] `json:"enabled,omitzero"`
	OrgOwners     param.Opt[bool] `json:"org_owners,omitzero"`
	ProjectOwners param.Opt[bool] `json:"project_owners,omitzero"`
	Addresses     []string        `json:"addresses,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParamsNotificationsEmail) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParamsNotificationsEmail
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParamsNotificationsEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationHealthAlertRuleNewParamsNotificationsWebhook struct {
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleNewParamsNotificationsWebhook) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleNewParamsNotificationsWebhook
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleNewParamsNotificationsWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationHealthAlertRuleUpdateParams struct {
	ExpectedVersion int64             `json:"expected_version" api:"required"`
	Enabled         param.Opt[bool]   `json:"enabled,omitzero"`
	Name            param.Opt[string] `json:"name,omitzero"`
	// Update settings for the current condition type. To change the type, create a new
	// alert rule.
	Condition AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion `json:"condition,omitzero"`
	Filters   AdminOrganizationHealthAlertRuleUpdateParamsFilters        `json:"filters,omitzero"`
	// Partially update notification settings. Omitted channels and fields retain their
	// current values. An empty object resets both channels to disabled.
	Notifications AdminOrganizationHealthAlertRuleUpdateParamsNotifications `json:"notifications,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion struct {
	OfErrorRate               *AdminOrganizationHealthAlertRuleUpdateParamsConditionErrorRate               `json:",omitzero,inline"`
	OfPromptCacheHitRate      *AdminOrganizationHealthAlertRuleUpdateParamsConditionPromptCacheHitRate      `json:",omitzero,inline"`
	OfRateLimitUtilization    *AdminOrganizationHealthAlertRuleUpdateParamsConditionRateLimitUtilization    `json:",omitzero,inline"`
	OfServiceTierFallbackRate *AdminOrganizationHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate `json:",omitzero,inline"`
	paramUnion
}

func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfErrorRate, u.OfPromptCacheHitRate, u.OfRateLimitUtilization, u.OfServiceTierFallbackRate)
}
func (u *AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) GetWindowSeconds() *int64 {
	if vt := u.OfErrorRate; vt != nil {
		return &vt.WindowSeconds
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) GetStatusClass() *string {
	if vt := u.OfErrorRate; vt != nil {
		return &vt.StatusClass
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) GetStatusCodes() []int64 {
	if vt := u.OfErrorRate; vt != nil {
		return vt.StatusCodes
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) GetMetric() *string {
	if vt := u.OfRateLimitUtilization; vt != nil {
		return &vt.Metric
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) GetConsecutiveMinutes() *int64 {
	if vt := u.OfRateLimitUtilization; vt != nil && vt.ConsecutiveMinutes.Valid() {
		return &vt.ConsecutiveMinutes.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) GetSourceTier() *string {
	if vt := u.OfServiceTierFallbackRate; vt != nil {
		return &vt.SourceTier
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) GetThreshold() *float64 {
	if vt := u.OfErrorRate; vt != nil {
		return (*float64)(&vt.Threshold)
	} else if vt := u.OfPromptCacheHitRate; vt != nil {
		return (*float64)(&vt.Threshold)
	} else if vt := u.OfRateLimitUtilization; vt != nil && vt.Threshold.Valid() {
		return &vt.Threshold.Value
	} else if vt := u.OfServiceTierFallbackRate; vt != nil {
		return (*float64)(&vt.Threshold)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion) GetType() *string {
	if vt := u.OfErrorRate; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfPromptCacheHitRate; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfRateLimitUtilization; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfServiceTierFallbackRate; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

func init() {
	apijson.RegisterUnion[AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion](
		"type",
		apijson.Discriminator[AdminOrganizationHealthAlertRuleUpdateParamsConditionErrorRate]("error_rate"),
		apijson.Discriminator[AdminOrganizationHealthAlertRuleUpdateParamsConditionPromptCacheHitRate]("prompt_cache_hit_rate"),
		apijson.Discriminator[AdminOrganizationHealthAlertRuleUpdateParamsConditionRateLimitUtilization]("rate_limit_utilization"),
		apijson.Discriminator[AdminOrganizationHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate]("service_tier_fallback_rate"),
	)
}

// The properties Threshold, Type, WindowSeconds are required.
type AdminOrganizationHealthAlertRuleUpdateParamsConditionErrorRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// Evaluation window in seconds. Must be 300, 900, or 1800 (5, 15, or 30 minutes).
	WindowSeconds int64   `json:"window_seconds" api:"required"`
	StatusCodes   []int64 `json:"status_codes,omitzero"`
	// Any of "all", "4xx", "5xx".
	StatusClass string `json:"status_class,omitzero"`
	// This field can be elided, and will marshal its zero value as "error_rate".
	Type constant.ErrorRate `json:"type" default:"error_rate"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParamsConditionErrorRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParamsConditionErrorRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParamsConditionErrorRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationHealthAlertRuleUpdateParamsConditionErrorRate](
		"status_class", "all", "4xx", "5xx",
	)
}

// The properties Threshold, Type are required.
type AdminOrganizationHealthAlertRuleUpdateParamsConditionPromptCacheHitRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "prompt_cache_hit_rate".
	Type constant.PromptCacheHitRate `json:"type" default:"prompt_cache_hit_rate"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParamsConditionPromptCacheHitRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParamsConditionPromptCacheHitRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParamsConditionPromptCacheHitRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Metric, Type are required.
type AdminOrganizationHealthAlertRuleUpdateParamsConditionRateLimitUtilization struct {
	// Any of "rpm", "tpm".
	Metric             string             `json:"metric,omitzero" api:"required"`
	ConsecutiveMinutes param.Opt[int64]   `json:"consecutive_minutes,omitzero"`
	Threshold          param.Opt[float64] `json:"threshold,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "rate_limit_utilization".
	Type constant.RateLimitUtilization `json:"type" default:"rate_limit_utilization"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParamsConditionRateLimitUtilization) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParamsConditionRateLimitUtilization
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParamsConditionRateLimitUtilization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationHealthAlertRuleUpdateParamsConditionRateLimitUtilization](
		"metric", "rpm", "tpm",
	)
}

// The properties Threshold, Type are required.
type AdminOrganizationHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// Any of "fast".
	SourceTier string `json:"source_tier,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "service_tier_fallback_rate".
	Type constant.ServiceTierFallbackRate `json:"type" default:"service_tier_fallback_rate"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate](
		"source_tier", "fast",
	)
}

type AdminOrganizationHealthAlertRuleUpdateParamsFilters struct {
	Models     []string `json:"models,omitzero"`
	ProjectIDs []string `json:"project_ids,omitzero"`
	// Any of "default", "priority", "flex", "scale".
	ServiceTiers      []string `json:"service_tiers,omitzero"`
	ObservabilityTags []string `json:"observability_tags,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParamsFilters) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParamsFilters
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParamsFilters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Partially update notification settings. Omitted channels and fields retain their
// current values. An empty object resets both channels to disabled.
type AdminOrganizationHealthAlertRuleUpdateParamsNotifications struct {
	Email   AdminOrganizationHealthAlertRuleUpdateParamsNotificationsEmail   `json:"email,omitzero"`
	Webhook AdminOrganizationHealthAlertRuleUpdateParamsNotificationsWebhook `json:"webhook,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParamsNotifications) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParamsNotifications
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParamsNotifications) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationHealthAlertRuleUpdateParamsNotificationsEmail struct {
	Enabled       param.Opt[bool] `json:"enabled,omitzero"`
	OrgOwners     param.Opt[bool] `json:"org_owners,omitzero"`
	ProjectOwners param.Opt[bool] `json:"project_owners,omitzero"`
	Addresses     []string        `json:"addresses,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParamsNotificationsEmail) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParamsNotificationsEmail
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParamsNotificationsEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationHealthAlertRuleUpdateParamsNotificationsWebhook struct {
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

func (r AdminOrganizationHealthAlertRuleUpdateParamsNotificationsWebhook) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationHealthAlertRuleUpdateParamsNotificationsWebhook
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationHealthAlertRuleUpdateParamsNotificationsWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationHealthAlertRuleListParams struct {
	Enabled param.Opt[bool]   `query:"enabled,omitzero" json:"-"`
	Limit   param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	Page    param.Opt[string] `query:"page,omitzero" json:"-"`
	// Any of "error_rate", "prompt_cache_hit_rate", "rate_limit_utilization",
	// "service_tier_fallback_rate".
	Type AdminOrganizationHealthAlertRuleListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AdminOrganizationHealthAlertRuleListParams]'s query
// parameters as `url.Values`.
func (r AdminOrganizationHealthAlertRuleListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AdminOrganizationHealthAlertRuleListParamsType string

const (
	AdminOrganizationHealthAlertRuleListParamsTypeErrorRate               AdminOrganizationHealthAlertRuleListParamsType = "error_rate"
	AdminOrganizationHealthAlertRuleListParamsTypePromptCacheHitRate      AdminOrganizationHealthAlertRuleListParamsType = "prompt_cache_hit_rate"
	AdminOrganizationHealthAlertRuleListParamsTypeRateLimitUtilization    AdminOrganizationHealthAlertRuleListParamsType = "rate_limit_utilization"
	AdminOrganizationHealthAlertRuleListParamsTypeServiceTierFallbackRate AdminOrganizationHealthAlertRuleListParamsType = "service_tier_fallback_rate"
)

type AdminOrganizationHealthAlertRuleDeleteParams struct {
	ExpectedVersion int64 `query:"expected_version" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [AdminOrganizationHealthAlertRuleDeleteParams]'s query
// parameters as `url.Values`.
func (r AdminOrganizationHealthAlertRuleDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
