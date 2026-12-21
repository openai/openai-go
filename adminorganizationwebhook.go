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
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
)

// AdminOrganizationWebhookService contains methods and other services that help
// with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationWebhookService] method instead.
type AdminOrganizationWebhookService struct {
	Options    []option.RequestOption
	EventTypes AdminOrganizationWebhookEventTypeService
}

// NewAdminOrganizationWebhookService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewAdminOrganizationWebhookService(opts ...option.RequestOption) (r AdminOrganizationWebhookService) {
	r = AdminOrganizationWebhookService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.EventTypes = NewAdminOrganizationWebhookEventTypeService(opts...)
	return
}

// Creates a webhook endpoint and returns its signing secret once. If a retry
// reports that the URL already exists after a lost response, list the endpoints
// and rotate the matching endpoint's secret.
func (r *AdminOrganizationWebhookService) New(ctx context.Context, body AdminOrganizationWebhookNewParams, opts ...option.RequestOption) (res *OrganizationWebhookEndpointWithSecret, err error) {
	opts = append([]option.RequestOption{option.WithMaxRetries(0)}, opts...)
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/webhook_endpoints"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a webhook endpoint for the authenticated organization.
func (r *AdminOrganizationWebhookService) Get(ctx context.Context, webhookEndpointID string, opts ...option.RequestOption) (res *OrganizationWebhookEndpoint, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/webhook_endpoints/%s", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates a webhook endpoint for the authenticated organization.
func (r *AdminOrganizationWebhookService) Update(ctx context.Context, webhookEndpointID string, body AdminOrganizationWebhookUpdateParams, opts ...option.RequestOption) (res *OrganizationWebhookEndpoint, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/webhook_endpoints/%s", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns webhook endpoints for the authenticated organization in creation order.
func (r *AdminOrganizationWebhookService) List(ctx context.Context, query AdminOrganizationWebhookListParams, opts ...option.RequestOption) (res *pagination.CursorPage[OrganizationWebhookEndpoint], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "organization/webhook_endpoints"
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

// Returns webhook endpoints for the authenticated organization in creation order.
func (r *AdminOrganizationWebhookService) ListAutoPaging(ctx context.Context, query AdminOrganizationWebhookListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[OrganizationWebhookEndpoint] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, query, opts...))
}

// Deletes a webhook endpoint for the authenticated organization.
func (r *AdminOrganizationWebhookService) Delete(ctx context.Context, webhookEndpointID string, opts ...option.RequestOption) (res *OrganizationWebhookDeletion, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/webhook_endpoints/%s", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Rotates the signing secret for a webhook endpoint in the authenticated
// organization.
func (r *AdminOrganizationWebhookService) RotateSecret(ctx context.Context, webhookEndpointID string, body AdminOrganizationWebhookRotateSecretParams, opts ...option.RequestOption) (res *OrganizationWebhookEndpointWithSecret, err error) {
	opts = append([]option.RequestOption{option.WithMaxRetries(0)}, opts...)
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/webhook_endpoints/%s/rotate_secret", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Sends a sample event to a webhook endpoint for the authenticated organization.
func (r *AdminOrganizationWebhookService) Test(ctx context.Context, webhookEndpointID string, body AdminOrganizationWebhookTestParams, opts ...option.RequestOption) (res *OrganizationWebhookTestResult, err error) {
	opts = append([]option.RequestOption{option.WithMaxRetries(0)}, opts...)
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/webhook_endpoints/%s/test", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Confirmation that the organization webhook endpoint was deleted.
type OrganizationWebhookDeletion struct {
	// The ID of the deleted webhook endpoint.
	ID string `json:"id" api:"required"`
	// Always true after deletion.
	//
	// Any of true.
	Deleted bool `json:"deleted" api:"required"`
	// The object type, which is always webhook_endpoint.deleted.
	Object constant.WebhookEndpointDeleted `json:"object" default:"webhook_endpoint.deleted"`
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
func (r OrganizationWebhookDeletion) RawJSON() string { return r.JSON.raw }
func (r *OrganizationWebhookDeletion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationWebhookEndpoint struct {
	// The unique ID of the webhook endpoint.
	ID string `json:"id" api:"required"`
	// The Unix timestamp when the endpoint was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// The event types that trigger deliveries to this endpoint.
	EventTypes []string `json:"event_types" api:"required"`
	// The human-readable name of the endpoint.
	Name string `json:"name" api:"required"`
	// The object type, which is always webhook_endpoint.
	Object constant.WebhookEndpoint `json:"object" default:"webhook_endpoint"`
	// A masked hint for the endpoint's signing secret.
	SigningSecretHint string `json:"signing_secret_hint" api:"required"`
	// Last configuration or signing-secret change. Null for legacy endpoints without a
	// timestamp.
	UpdatedAt int64 `json:"updated_at" api:"required" format:"unixtime"`
	// The HTTPS URL that receives webhook deliveries.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		CreatedAt         respjson.Field
		EventTypes        respjson.Field
		Name              respjson.Field
		Object            respjson.Field
		SigningSecretHint respjson.Field
		UpdatedAt         respjson.Field
		URL               respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationWebhookEndpoint) RawJSON() string { return r.JSON.raw }
func (r *OrganizationWebhookEndpoint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationWebhookEndpointWithSecret struct {
	// The unique ID of the webhook endpoint.
	ID string `json:"id" api:"required"`
	// The Unix timestamp when the endpoint was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// The event types that trigger deliveries to this endpoint.
	EventTypes []string `json:"event_types" api:"required"`
	// The human-readable name of the endpoint.
	Name string `json:"name" api:"required"`
	// The object type, which is always webhook_endpoint.
	Object constant.WebhookEndpoint `json:"object" default:"webhook_endpoint"`
	// The endpoint's signing secret. This is returned only when the endpoint is
	// created or the secret is rotated.
	SigningSecret string `json:"signing_secret" api:"required"`
	// A masked hint for the endpoint's signing secret.
	SigningSecretHint string `json:"signing_secret_hint" api:"required"`
	// Last configuration or signing-secret change. Null for legacy endpoints without a
	// timestamp.
	UpdatedAt int64 `json:"updated_at" api:"required" format:"unixtime"`
	// The HTTPS URL that receives webhook deliveries.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		CreatedAt         respjson.Field
		EventTypes        respjson.Field
		Name              respjson.Field
		Object            respjson.Field
		SigningSecret     respjson.Field
		SigningSecretHint respjson.Field
		UpdatedAt         respjson.Field
		URL               respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationWebhookEndpointWithSecret) RawJSON() string { return r.JSON.raw }
func (r *OrganizationWebhookEndpointWithSecret) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Webhook event types available to the authenticated organization.
type OrganizationWebhookEventTypeList struct {
	// The webhook event types available to the authenticated organization.
	Data []string `json:"data" api:"required"`
	// The object type, which is always list.
	Object constant.List `json:"object" default:"list"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationWebhookEventTypeList) RawJSON() string { return r.JSON.raw }
func (r *OrganizationWebhookEventTypeList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The destination response for an organization webhook test delivery.
type OrganizationWebhookTestResult struct {
	// The event type sent in the test.
	EventType string `json:"event_type" api:"required"`
	// The object type, which is always webhook_endpoint.test.
	Object constant.WebhookEndpointTest `json:"object" default:"webhook_endpoint.test"`
	// The HTTP status code returned by the endpoint.
	StatusCode int64 `json:"status_code" api:"required"`
	// Whether the test request completed. Always true for returned results; use
	// status_code to determine the endpoint response.
	//
	// Any of true.
	Success bool `json:"success" api:"required"`
	// The ID of the webhook endpoint that received the test.
	WebhookEndpointID string `json:"webhook_endpoint_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventType         respjson.Field
		Object            respjson.Field
		StatusCode        respjson.Field
		Success           respjson.Field
		WebhookEndpointID respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationWebhookTestResult) RawJSON() string { return r.JSON.raw }
func (r *OrganizationWebhookTestResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationWebhookNewParams struct {
	// The event types that trigger deliveries to this endpoint.
	EventTypes []string `json:"event_types,omitzero" api:"required"`
	// A human-readable name for the webhook endpoint.
	Name string `json:"name" api:"required"`
	// The HTTPS URL that receives webhook deliveries.
	URL string `json:"url" api:"required"`
	paramObj
}

func (r AdminOrganizationWebhookNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationWebhookNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationWebhookNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationWebhookUpdateParams struct {
	// A new human-readable name for the webhook endpoint.
	Name param.Opt[string] `json:"name,omitzero"`
	// A new HTTPS URL that receives webhook deliveries.
	URL param.Opt[string] `json:"url,omitzero"`
	// The complete set of event types that should trigger deliveries.
	EventTypes []string `json:"event_types,omitzero"`
	paramObj
}

func (r AdminOrganizationWebhookUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationWebhookUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationWebhookUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationWebhookListParams struct {
	// ID of the last webhook endpoint from the previous page.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Maximum number of webhook endpoints to return. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Creation order, with ID as the tie-breaker.
	//
	// Any of "asc", "desc".
	Order AdminOrganizationWebhookListParamsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AdminOrganizationWebhookListParams]'s query parameters as
// `url.Values`.
func (r AdminOrganizationWebhookListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Creation order, with ID as the tie-breaker.
type AdminOrganizationWebhookListParamsOrder string

const (
	AdminOrganizationWebhookListParamsOrderAsc  AdminOrganizationWebhookListParamsOrder = "asc"
	AdminOrganizationWebhookListParamsOrderDesc AdminOrganizationWebhookListParamsOrder = "desc"
)

type AdminOrganizationWebhookRotateSecretParams struct {
	// Whether to keep the previous signing secret valid for 24 hours after rotation.
	// Defaults to true for workspace safety alerts and false for other organization
	// webhooks. Set to false to invalidate the previous secret immediately.
	KeepOldSecretActiveFor24Hours param.Opt[bool] `json:"keep_old_secret_active_for_24_hours,omitzero"`
	paramObj
}

func (r AdminOrganizationWebhookRotateSecretParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationWebhookRotateSecretParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationWebhookRotateSecretParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AdminOrganizationWebhookTestParams struct {
	// The event type to send as a sample delivery.
	EventType string `json:"event_type" api:"required"`
	paramObj
}

func (r AdminOrganizationWebhookTestParams) MarshalJSON() (data []byte, err error) {
	type shadow AdminOrganizationWebhookTestParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AdminOrganizationWebhookTestParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
