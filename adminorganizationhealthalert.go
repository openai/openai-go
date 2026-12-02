// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

// AdminOrganizationHealthAlertService contains methods and other services that
// help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationHealthAlertService] method instead.
type AdminOrganizationHealthAlertService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationHealthAlertService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewAdminOrganizationHealthAlertService(opts ...option.RequestOption) (r AdminOrganizationHealthAlertService) {
	r = AdminOrganizationHealthAlertService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Retrieve an immutable trigger or recovery snapshot, retained for 30 days.
func (r *AdminOrganizationHealthAlertService) Get(ctx context.Context, alertID string, opts ...option.RequestOption) (res *HealthAlert, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if alertID == "" {
		err = errors.New("missing required alert_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/health/alerts/%s", alertID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type HealthAlert struct {
	ID          string `json:"id" api:"required"`
	AlertRuleID string `json:"alert_rule_id" api:"required"`
	// Initial notification persistence, in Unix seconds.
	CreatedAt   int64                       `json:"created_at" api:"required"`
	Dimensions  HealthAlertDimensions       `json:"dimensions" api:"required"`
	Measurement HealthAlertMeasurementUnion `json:"measurement" api:"required"`
	// Any of "health.alert", "service_health.alert".
	Object HealthAlertObject `json:"object" api:"required"`
	// Evaluated transition time, in Unix seconds.
	OccurredAt int64 `json:"occurred_at" api:"required"`
	// Any of "triggered", "resolved".
	Type   HealthAlertType   `json:"type" api:"required"`
	Window HealthAlertWindow `json:"window" api:"required"`
	// Present only on legacy notifications.
	GroupBy []string `json:"group_by"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AlertRuleID respjson.Field
		CreatedAt   respjson.Field
		Dimensions  respjson.Field
		Measurement respjson.Field
		Object      respjson.Field
		OccurredAt  respjson.Field
		Type        respjson.Field
		Window      respjson.Field
		GroupBy     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlert) RawJSON() string { return r.JSON.raw }
func (r *HealthAlert) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertDimensions struct {
	Model       string `json:"model" api:"required"`
	ProjectID   string `json:"project_id" api:"required"`
	ServiceTier string `json:"service_tier" api:"required"`
	// Independently evaluated 4xx or 5xx code. Omitted for legacy aggregate snapshots
	// and other alert types.
	HTTPStatus       int64  `json:"http_status"`
	ObservabilityTag string `json:"observability_tag"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Model            respjson.Field
		ProjectID        respjson.Field
		ServiceTier      respjson.Field
		HTTPStatus       respjson.Field
		ObservabilityTag respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertDimensions) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertDimensions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// HealthAlertMeasurementUnion contains all possible properties and values from
// [HealthAlertMeasurementErrorRate], [HealthAlertMeasurementPromptCacheHitRate],
// [HealthAlertMeasurementRateLimitUtilization],
// [HealthAlertMeasurementServiceTierFallbackRate].
//
// Use the [HealthAlertMeasurementUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type HealthAlertMeasurementUnion struct {
	// This field is from variant [HealthAlertMeasurementErrorRate].
	ErrorCount int64 `json:"error_count"`
	// This field is from variant [HealthAlertMeasurementErrorRate].
	RequestCount int64   `json:"request_count"`
	Threshold    float64 `json:"threshold"`
	// Any of "error_rate", "prompt_cache_hit_rate", "rate_limit_utilization",
	// "service_tier_fallback_rate".
	Type  string  `json:"type"`
	Value float64 `json:"value"`
	// This field is from variant [HealthAlertMeasurementPromptCacheHitRate].
	CachedInputTokenCount int64 `json:"cached_input_token_count"`
	// This field is from variant [HealthAlertMeasurementPromptCacheHitRate].
	InputTokenCount int64 `json:"input_token_count"`
	// This field is from variant [HealthAlertMeasurementRateLimitUtilization].
	ConsecutiveMinutes int64 `json:"consecutive_minutes"`
	// This field is from variant [HealthAlertMeasurementRateLimitUtilization].
	Metric string `json:"metric"`
	// This field is from variant [HealthAlertMeasurementRateLimitUtilization].
	RateLimitScope string `json:"rate_limit_scope"`
	// This field is from variant [HealthAlertMeasurementServiceTierFallbackRate].
	EligibleAttemptCount int64 `json:"eligible_attempt_count"`
	// This field is from variant [HealthAlertMeasurementServiceTierFallbackRate].
	FallbackCount int64 `json:"fallback_count"`
	// This field is from variant [HealthAlertMeasurementServiceTierFallbackRate].
	SourceTier string `json:"source_tier"`
	JSON       struct {
		ErrorCount            respjson.Field
		RequestCount          respjson.Field
		Threshold             respjson.Field
		Type                  respjson.Field
		Value                 respjson.Field
		CachedInputTokenCount respjson.Field
		InputTokenCount       respjson.Field
		ConsecutiveMinutes    respjson.Field
		Metric                respjson.Field
		RateLimitScope        respjson.Field
		EligibleAttemptCount  respjson.Field
		FallbackCount         respjson.Field
		SourceTier            respjson.Field
		raw                   string
	} `json:"-"`
}

// anyHealthAlertMeasurement is implemented by each variant of
// [HealthAlertMeasurementUnion] to add type safety for the return type of
// [HealthAlertMeasurementUnion.AsAny]
type anyHealthAlertMeasurement interface {
	implHealthAlertMeasurementUnion()
}

func (HealthAlertMeasurementErrorRate) implHealthAlertMeasurementUnion()               {}
func (HealthAlertMeasurementPromptCacheHitRate) implHealthAlertMeasurementUnion()      {}
func (HealthAlertMeasurementRateLimitUtilization) implHealthAlertMeasurementUnion()    {}
func (HealthAlertMeasurementServiceTierFallbackRate) implHealthAlertMeasurementUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := HealthAlertMeasurementUnion.AsAny().(type) {
//	case openai.HealthAlertMeasurementErrorRate:
//	case openai.HealthAlertMeasurementPromptCacheHitRate:
//	case openai.HealthAlertMeasurementRateLimitUtilization:
//	case openai.HealthAlertMeasurementServiceTierFallbackRate:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u HealthAlertMeasurementUnion) AsAny() anyHealthAlertMeasurement {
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

func (u HealthAlertMeasurementUnion) AsErrorRate() (v HealthAlertMeasurementErrorRate) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HealthAlertMeasurementUnion) AsPromptCacheHitRate() (v HealthAlertMeasurementPromptCacheHitRate) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HealthAlertMeasurementUnion) AsRateLimitUtilization() (v HealthAlertMeasurementRateLimitUtilization) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u HealthAlertMeasurementUnion) AsServiceTierFallbackRate() (v HealthAlertMeasurementServiceTierFallbackRate) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u HealthAlertMeasurementUnion) RawJSON() string { return u.JSON.raw }

func (r *HealthAlertMeasurementUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertMeasurementErrorRate struct {
	// Requests with dimensions.http_status for per-status rules; all 5xx errors for
	// legacy aggregate snapshots.
	ErrorCount int64 `json:"error_count" api:"required"`
	// All matching requests, including successes and other HTTP statuses.
	RequestCount int64              `json:"request_count" api:"required"`
	Threshold    float64            `json:"threshold" api:"required"`
	Type         constant.ErrorRate `json:"type" default:"error_rate"`
	Value        float64            `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ErrorCount   respjson.Field
		RequestCount respjson.Field
		Threshold    respjson.Field
		Type         respjson.Field
		Value        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertMeasurementErrorRate) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertMeasurementErrorRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertMeasurementPromptCacheHitRate struct {
	CachedInputTokenCount int64                       `json:"cached_input_token_count" api:"required"`
	InputTokenCount       int64                       `json:"input_token_count" api:"required"`
	Threshold             float64                     `json:"threshold" api:"required"`
	Type                  constant.PromptCacheHitRate `json:"type" default:"prompt_cache_hit_rate"`
	Value                 float64                     `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CachedInputTokenCount respjson.Field
		InputTokenCount       respjson.Field
		Threshold             respjson.Field
		Type                  respjson.Field
		Value                 respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertMeasurementPromptCacheHitRate) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertMeasurementPromptCacheHitRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertMeasurementRateLimitUtilization struct {
	// Configured consecutive breaching minutes required to trigger.
	ConsecutiveMinutes int64 `json:"consecutive_minutes" api:"required"`
	// Any of "rpm", "tpm".
	Metric string `json:"metric" api:"required"`
	// Enforced quota scope, which can be shared by multiple models.
	RateLimitScope string                        `json:"rate_limit_scope" api:"required"`
	Threshold      float64                       `json:"threshold" api:"required"`
	Type           constant.RateLimitUtilization `json:"type" default:"rate_limit_utilization"`
	// Peak utilization of the enforced bucket in the evaluated minute.
	Value float64 `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConsecutiveMinutes respjson.Field
		Metric             respjson.Field
		RateLimitScope     respjson.Field
		Threshold          respjson.Field
		Type               respjson.Field
		Value              respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertMeasurementRateLimitUtilization) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertMeasurementRateLimitUtilization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertMeasurementServiceTierFallbackRate struct {
	// Eligible routing attempts in the evaluated window.
	EligibleAttemptCount int64 `json:"eligible_attempt_count" api:"required"`
	// Eligible attempts downgraded to standard due to capacity.
	FallbackCount int64 `json:"fallback_count" api:"required"`
	// Effective requested service tier.
	//
	// Any of "fast".
	SourceTier string                           `json:"source_tier" api:"required"`
	Threshold  float64                          `json:"threshold" api:"required"`
	Type       constant.ServiceTierFallbackRate `json:"type" default:"service_tier_fallback_rate"`
	// Fallback count divided by eligible attempt count.
	Value float64 `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EligibleAttemptCount respjson.Field
		FallbackCount        respjson.Field
		SourceTier           respjson.Field
		Threshold            respjson.Field
		Type                 respjson.Field
		Value                respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertMeasurementServiceTierFallbackRate) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertMeasurementServiceTierFallbackRate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HealthAlertObject string

const (
	HealthAlertObjectHealthAlert        HealthAlertObject = "health.alert"
	HealthAlertObjectServiceHealthAlert HealthAlertObject = "service_health.alert"
)

type HealthAlertType string

const (
	HealthAlertTypeTriggered HealthAlertType = "triggered"
	HealthAlertTypeResolved  HealthAlertType = "resolved"
)

type HealthAlertWindow struct {
	// Exclusive window end, in Unix seconds.
	EndedAt int64 `json:"ended_at" api:"required"`
	// Inclusive window start, in Unix seconds.
	StartedAt int64 `json:"started_at" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndedAt     respjson.Field
		StartedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertWindow) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
