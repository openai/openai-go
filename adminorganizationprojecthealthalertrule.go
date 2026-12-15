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
	"github.com/openai/openai-go/v4/shared/constant"
)

// AdminOrganizationProjectHealthAlertRuleService contains methods and other
// services that help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationProjectHealthAlertRuleService] method instead.
type AdminOrganizationProjectHealthAlertRuleService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationProjectHealthAlertRuleService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewAdminOrganizationProjectHealthAlertRuleService(opts ...option.RequestOption) (r AdminOrganizationProjectHealthAlertRuleService) {
	r = AdminOrganizationProjectHealthAlertRuleService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Create a project-owned health alert rule. Project filters are bound to the URL
// project.
func (r *AdminOrganizationProjectHealthAlertRuleService) New(ctx context.Context, projectID string, body AdminOrganizationProjectHealthAlertRuleNewParams, opts ...option.RequestOption) (res *HealthAlertRule, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/health/alert_rules", projectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve the current configuration of a health alert rule owned by this project.
func (r *AdminOrganizationProjectHealthAlertRuleService) Get(ctx context.Context, projectID string, alertRuleID string, opts ...option.RequestOption) (res *HealthAlertRule, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if alertRuleID == "" {
		err = errors.New("missing required alert_rule_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/health/alert_rules/%s", projectID, alertRuleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update a project-owned health alert rule using its current version. Omitted
// fields are preserved.
func (r *AdminOrganizationProjectHealthAlertRuleService) Update(ctx context.Context, projectID string, alertRuleID string, body AdminOrganizationProjectHealthAlertRuleUpdateParams, opts ...option.RequestOption) (res *HealthAlertRule, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if alertRuleID == "" {
		err = errors.New("missing required alert_rule_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/health/alert_rules/%s", projectID, alertRuleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List health alert rules owned by this project. Follow next even when a page has
// no data.
func (r *AdminOrganizationProjectHealthAlertRuleService) List(ctx context.Context, projectID string, query AdminOrganizationProjectHealthAlertRuleListParams, opts ...option.RequestOption) (res *pagination.TokenPage[HealthAlertRule], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/health/alert_rules", projectID)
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

// List health alert rules owned by this project. Follow next even when a page has
// no data.
func (r *AdminOrganizationProjectHealthAlertRuleService) ListAutoPaging(ctx context.Context, projectID string, query AdminOrganizationProjectHealthAlertRuleListParams, opts ...option.RequestOption) *pagination.TokenPageAutoPager[HealthAlertRule] {
	return pagination.NewTokenPageAutoPager(r.List(ctx, projectID, query, opts...))
}

// Delete a project-owned health alert rule using its current version.
func (r *AdminOrganizationProjectHealthAlertRuleService) Delete(ctx context.Context, projectID string, alertRuleID string, body AdminOrganizationProjectHealthAlertRuleDeleteParams, opts ...option.RequestOption) (res *DeletedHealthAlertRule, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if alertRuleID == "" {
		err = errors.New("missing required alert_rule_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/health/alert_rules/%s", projectID, alertRuleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

type AdminOrganizationProjectHealthAlertRuleNewParams struct {
	Condition     AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion `json:"condition,omitzero" api:"required"`
	Name          string                                                         `json:"name" api:"required"`
	Enabled       param.Opt[bool]                                                `json:"enabled,omitzero"`
	Filters       AdminOrganizationProjectHealthAlertRuleNewParamsFilters        `json:"filters,omitzero"`
	Notifications AdminOrganizationProjectHealthAlertRuleNewParamsNotifications  `json:"notifications,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion struct {
	OfErrorRate               *AdminOrganizationProjectHealthAlertRuleNewParamsConditionErrorRate               `json:",omitzero,inline"`
	OfPromptCacheHitRate      *AdminOrganizationProjectHealthAlertRuleNewParamsConditionPromptCacheHitRate      `json:",omitzero,inline"`
	OfRateLimitUtilization    *AdminOrganizationProjectHealthAlertRuleNewParamsConditionRateLimitUtilization    `json:",omitzero,inline"`
	OfServiceTierFallbackRate *AdminOrganizationProjectHealthAlertRuleNewParamsConditionServiceTierFallbackRate `json:",omitzero,inline"`
	paramUnion
}

func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfErrorRate, u.OfPromptCacheHitRate, u.OfRateLimitUtilization, u.OfServiceTierFallbackRate)
}
func (u *AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) GetWindowSeconds() *int64 {
	if vt := u.OfErrorRate; vt != nil {
		return &vt.WindowSeconds
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) GetStatusClass() *string {
	if vt := u.OfErrorRate; vt != nil {
		return &vt.StatusClass
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) GetStatusCodes() []int64 {
	if vt := u.OfErrorRate; vt != nil {
		return vt.StatusCodes
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) GetMetric() *string {
	if vt := u.OfRateLimitUtilization; vt != nil {
		return &vt.Metric
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) GetConsecutiveMinutes() *int64 {
	if vt := u.OfRateLimitUtilization; vt != nil && vt.ConsecutiveMinutes.Valid() {
		return &vt.ConsecutiveMinutes.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) GetSourceTier() *string {
	if vt := u.OfServiceTierFallbackRate; vt != nil {
		return &vt.SourceTier
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) GetThreshold() *float64 {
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
func (u AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion) GetType() *string {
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
	apijson.RegisterUnion[AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion](
		"type",
		apijson.Discriminator[AdminOrganizationProjectHealthAlertRuleNewParamsConditionErrorRate]("error_rate"),
		apijson.Discriminator[AdminOrganizationProjectHealthAlertRuleNewParamsConditionPromptCacheHitRate]("prompt_cache_hit_rate"),
		apijson.Discriminator[AdminOrganizationProjectHealthAlertRuleNewParamsConditionRateLimitUtilization]("rate_limit_utilization"),
		apijson.Discriminator[AdminOrganizationProjectHealthAlertRuleNewParamsConditionServiceTierFallbackRate]("service_tier_fallback_rate"),
	)
}

// The properties Threshold, Type, WindowSeconds are required.
type AdminOrganizationProjectHealthAlertRuleNewParamsConditionErrorRate struct {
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

func (r AdminOrganizationProjectHealthAlertRuleNewParamsConditionErrorRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParamsConditionErrorRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParamsConditionErrorRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationProjectHealthAlertRuleNewParamsConditionErrorRate](
		"status_class", "all", "4xx", "5xx",
	)
}

// The properties Threshold, Type are required.
type AdminOrganizationProjectHealthAlertRuleNewParamsConditionPromptCacheHitRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "prompt_cache_hit_rate".
	Type constant.PromptCacheHitRate `json:"type" default:"prompt_cache_hit_rate"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleNewParamsConditionPromptCacheHitRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParamsConditionPromptCacheHitRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParamsConditionPromptCacheHitRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Metric, Type are required.
type AdminOrganizationProjectHealthAlertRuleNewParamsConditionRateLimitUtilization struct {
	// Any of "rpm", "tpm".
	Metric             string             `json:"metric,omitzero" api:"required"`
	ConsecutiveMinutes param.Opt[int64]   `json:"consecutive_minutes,omitzero"`
	Threshold          param.Opt[float64] `json:"threshold,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "rate_limit_utilization".
	Type constant.RateLimitUtilization `json:"type" default:"rate_limit_utilization"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleNewParamsConditionRateLimitUtilization) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParamsConditionRateLimitUtilization
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParamsConditionRateLimitUtilization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationProjectHealthAlertRuleNewParamsConditionRateLimitUtilization](
		"metric", "rpm", "tpm",
	)
}

// The properties Threshold, Type are required.
type AdminOrganizationProjectHealthAlertRuleNewParamsConditionServiceTierFallbackRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// Any of "fast".
	SourceTier string `json:"source_tier,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "service_tier_fallback_rate".
	Type constant.ServiceTierFallbackRate `json:"type" default:"service_tier_fallback_rate"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleNewParamsConditionServiceTierFallbackRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParamsConditionServiceTierFallbackRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParamsConditionServiceTierFallbackRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationProjectHealthAlertRuleNewParamsConditionServiceTierFallbackRate](
		"source_tier", "fast",
	)
}

type AdminOrganizationProjectHealthAlertRuleNewParamsFilters struct {
	Models     []string `json:"models,omitzero"`
	ProjectIDs []string `json:"project_ids,omitzero"`
	// Any of "default", "priority", "flex", "scale".
	ServiceTiers      []string `json:"service_tiers,omitzero"`
	ObservabilityTags []string `json:"observability_tags,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleNewParamsFilters) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParamsFilters
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParamsFilters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationProjectHealthAlertRuleNewParamsNotifications struct {
	Email   AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsEmail   `json:"email,omitzero"`
	Webhook AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsWebhook `json:"webhook,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleNewParamsNotifications) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParamsNotifications
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParamsNotifications) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsEmail struct {
	Enabled       param.Opt[bool] `json:"enabled,omitzero"`
	OrgOwners     param.Opt[bool] `json:"org_owners,omitzero"`
	ProjectOwners param.Opt[bool] `json:"project_owners,omitzero"`
	Addresses     []string        `json:"addresses,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsEmail) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsEmail
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsWebhook struct {
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsWebhook) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsWebhook
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationProjectHealthAlertRuleUpdateParams struct {
	ExpectedVersion int64             `json:"expected_version" api:"required"`
	Enabled         param.Opt[bool]   `json:"enabled,omitzero"`
	Name            param.Opt[string] `json:"name,omitzero"`
	// Update settings for the current condition type. To change the type, create a new
	// alert rule.
	Condition AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion `json:"condition,omitzero"`
	Filters   AdminOrganizationProjectHealthAlertRuleUpdateParamsFilters        `json:"filters,omitzero"`
	// Partially update notification settings. Omitted channels and fields retain their
	// current values. An empty object resets both channels to disabled.
	Notifications AdminOrganizationProjectHealthAlertRuleUpdateParamsNotifications `json:"notifications,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion struct {
	OfErrorRate               *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionErrorRate               `json:",omitzero,inline"`
	OfPromptCacheHitRate      *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionPromptCacheHitRate      `json:",omitzero,inline"`
	OfRateLimitUtilization    *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionRateLimitUtilization    `json:",omitzero,inline"`
	OfServiceTierFallbackRate *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate `json:",omitzero,inline"`
	paramUnion
}

func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfErrorRate, u.OfPromptCacheHitRate, u.OfRateLimitUtilization, u.OfServiceTierFallbackRate)
}
func (u *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) GetWindowSeconds() *int64 {
	if vt := u.OfErrorRate; vt != nil {
		return &vt.WindowSeconds
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) GetStatusClass() *string {
	if vt := u.OfErrorRate; vt != nil {
		return &vt.StatusClass
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) GetStatusCodes() []int64 {
	if vt := u.OfErrorRate; vt != nil {
		return vt.StatusCodes
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) GetMetric() *string {
	if vt := u.OfRateLimitUtilization; vt != nil {
		return &vt.Metric
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) GetConsecutiveMinutes() *int64 {
	if vt := u.OfRateLimitUtilization; vt != nil && vt.ConsecutiveMinutes.Valid() {
		return &vt.ConsecutiveMinutes.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) GetSourceTier() *string {
	if vt := u.OfServiceTierFallbackRate; vt != nil {
		return &vt.SourceTier
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) GetThreshold() *float64 {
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
func (u AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion) GetType() *string {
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
	apijson.RegisterUnion[AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion](
		"type",
		apijson.Discriminator[AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionErrorRate]("error_rate"),
		apijson.Discriminator[AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionPromptCacheHitRate]("prompt_cache_hit_rate"),
		apijson.Discriminator[AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionRateLimitUtilization]("rate_limit_utilization"),
		apijson.Discriminator[AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate]("service_tier_fallback_rate"),
	)
}

// The properties Threshold, Type, WindowSeconds are required.
type AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionErrorRate struct {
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

func (r AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionErrorRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionErrorRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionErrorRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionErrorRate](
		"status_class", "all", "4xx", "5xx",
	)
}

// The properties Threshold, Type are required.
type AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionPromptCacheHitRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// This field can be elided, and will marshal its zero value as
	// "prompt_cache_hit_rate".
	Type constant.PromptCacheHitRate `json:"type" default:"prompt_cache_hit_rate"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionPromptCacheHitRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionPromptCacheHitRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionPromptCacheHitRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Metric, Type are required.
type AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionRateLimitUtilization struct {
	// Any of "rpm", "tpm".
	Metric             string             `json:"metric,omitzero" api:"required"`
	ConsecutiveMinutes param.Opt[int64]   `json:"consecutive_minutes,omitzero"`
	Threshold          param.Opt[float64] `json:"threshold,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "rate_limit_utilization".
	Type constant.RateLimitUtilization `json:"type" default:"rate_limit_utilization"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionRateLimitUtilization) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionRateLimitUtilization
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionRateLimitUtilization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionRateLimitUtilization](
		"metric", "rpm", "tpm",
	)
}

// The properties Threshold, Type are required.
type AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate struct {
	Threshold float64 `json:"threshold" api:"required"`
	// Any of "fast".
	SourceTier string `json:"source_tier,omitzero"`
	// This field can be elided, and will marshal its zero value as
	// "service_tier_fallback_rate".
	Type constant.ServiceTierFallbackRate `json:"type" default:"service_tier_fallback_rate"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionServiceTierFallbackRate](
		"source_tier", "fast",
	)
}

type AdminOrganizationProjectHealthAlertRuleUpdateParamsFilters struct {
	Models     []string `json:"models,omitzero"`
	ProjectIDs []string `json:"project_ids,omitzero"`
	// Any of "default", "priority", "flex", "scale".
	ServiceTiers      []string `json:"service_tiers,omitzero"`
	ObservabilityTags []string `json:"observability_tags,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleUpdateParamsFilters) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParamsFilters
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParamsFilters) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Partially update notification settings. Omitted channels and fields retain their
// current values. An empty object resets both channels to disabled.
type AdminOrganizationProjectHealthAlertRuleUpdateParamsNotifications struct {
	Email   AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsEmail   `json:"email,omitzero"`
	Webhook AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsWebhook `json:"webhook,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleUpdateParamsNotifications) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParamsNotifications
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParamsNotifications) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsEmail struct {
	Enabled       param.Opt[bool] `json:"enabled,omitzero"`
	OrgOwners     param.Opt[bool] `json:"org_owners,omitzero"`
	ProjectOwners param.Opt[bool] `json:"project_owners,omitzero"`
	Addresses     []string        `json:"addresses,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsEmail) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsEmail
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsWebhook struct {
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

func (r AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsWebhook) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsWebhook
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsWebhook) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationProjectHealthAlertRuleListParams struct {
	Enabled param.Opt[bool]   `query:"enabled,omitzero" json:"-"`
	Limit   param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	Page    param.Opt[string] `query:"page,omitzero" json:"-"`
	// Any of "error_rate", "prompt_cache_hit_rate", "rate_limit_utilization",
	// "service_tier_fallback_rate".
	Type AdminOrganizationProjectHealthAlertRuleListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AdminOrganizationProjectHealthAlertRuleListParams]'s query
// parameters as `url.Values`.
func (r AdminOrganizationProjectHealthAlertRuleListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AdminOrganizationProjectHealthAlertRuleListParamsType string

const (
	AdminOrganizationProjectHealthAlertRuleListParamsTypeErrorRate               AdminOrganizationProjectHealthAlertRuleListParamsType = "error_rate"
	AdminOrganizationProjectHealthAlertRuleListParamsTypePromptCacheHitRate      AdminOrganizationProjectHealthAlertRuleListParamsType = "prompt_cache_hit_rate"
	AdminOrganizationProjectHealthAlertRuleListParamsTypeRateLimitUtilization    AdminOrganizationProjectHealthAlertRuleListParamsType = "rate_limit_utilization"
	AdminOrganizationProjectHealthAlertRuleListParamsTypeServiceTierFallbackRate AdminOrganizationProjectHealthAlertRuleListParamsType = "service_tier_fallback_rate"
)

type AdminOrganizationProjectHealthAlertRuleDeleteParams struct {
	ExpectedVersion int64 `query:"expected_version" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [AdminOrganizationProjectHealthAlertRuleDeleteParams]'s
// query parameters as `url.Values`.
func (r AdminOrganizationProjectHealthAlertRuleDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
