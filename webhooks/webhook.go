// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/apiquery"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/pagination"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
	"github.com/tidwall/gjson"
)

// WebhookService contains methods and other services that help with interacting
// with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWebhookService] method instead.
type WebhookService struct {
	Options    []option.RequestOption
	EventTypes EventTypeService
}

// NewWebhookService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewWebhookService(opts ...option.RequestOption) (r WebhookService) {
	r = WebhookService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.EventTypes = NewEventTypeService(opts...)
	return
}

// Creates a webhook endpoint for the authenticated project.
func (r *WebhookService) New(ctx context.Context, body WebhookNewParams, opts ...option.RequestOption) (res *WebhookEndpointWithSecret, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "webhook_endpoints"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a webhook endpoint for the authenticated project.
func (r *WebhookService) Get(ctx context.Context, webhookEndpointID string, opts ...option.RequestOption) (res *WebhookEndpoint, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("webhook_endpoints/%s", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates a webhook endpoint for the authenticated project.
func (r *WebhookService) Update(ctx context.Context, webhookEndpointID string, body WebhookUpdateParams, opts ...option.RequestOption) (res *WebhookEndpoint, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("webhook_endpoints/%s", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns webhook endpoints for the authenticated project in newest-first order.
func (r *WebhookService) List(ctx context.Context, query WebhookListParams, opts ...option.RequestOption) (res *pagination.CursorPage[WebhookEndpoint], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "webhook_endpoints"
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

// Returns webhook endpoints for the authenticated project in newest-first order.
func (r *WebhookService) ListAutoPaging(ctx context.Context, query WebhookListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[WebhookEndpoint] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, query, opts...))
}

// Deletes a webhook endpoint for the authenticated project.
func (r *WebhookService) Delete(ctx context.Context, webhookEndpointID string, opts ...option.RequestOption) (res *DeletedWebhookEndpoint, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("webhook_endpoints/%s", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Rotates the signing secret for a webhook endpoint in the authenticated project.
func (r *WebhookService) RotateSecret(ctx context.Context, webhookEndpointID string, body WebhookRotateSecretParams, opts ...option.RequestOption) (res *WebhookEndpointWithSecret, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("webhook_endpoints/%s/rotate_secret", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Sends a sample event to a webhook endpoint for the authenticated project.
func (r *WebhookService) Test(ctx context.Context, webhookEndpointID string, body WebhookTestParams, opts ...option.RequestOption) (res *WebhookEndpointTestResult, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if webhookEndpointID == "" {
		err = errors.New("missing required webhook_endpoint_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("webhook_endpoints/%s/test", webhookEndpointID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Validates that the given payload was sent by OpenAI and parses the payload.
func (r *WebhookService) Unwrap(body []byte, headers http.Header, opts ...option.RequestOption) (*UnwrapWebhookEventUnion, error) {
	return unwrapWebhook(r, body, headers, opts...)
}

// UnwrapWithTolerance validates that the given payload was sent by OpenAI using custom tolerance, then parses the payload.
// tolerance specifies the maximum age of the webhook.
func (r *WebhookService) UnwrapWithTolerance(body []byte, headers http.Header, tolerance time.Duration, opts ...option.RequestOption) (*UnwrapWebhookEventUnion, error) {
	return unwrapWebhookWithTolerance(r, body, headers, tolerance, opts...)
}

// UnwrapWithToleranceAndTime validates that the given payload was sent by OpenAI using custom tolerance and time, then parses the payload.
// tolerance specifies the maximum age of the webhook.
// now allows specifying the current time for testing purposes.
func (r *WebhookService) UnwrapWithToleranceAndTime(body []byte, headers http.Header, tolerance time.Duration, now time.Time, opts ...option.RequestOption) (*UnwrapWebhookEventUnion, error) {
	return unwrapWebhookWithToleranceAndTime(r, body, headers, tolerance, now, opts...)
}

// VerifySignature validates whether or not the webhook payload was sent by OpenAI.
// An error will be raised if the webhook signature is invalid.
// tolerance specifies the maximum age of the webhook (default: 5 minutes).
func (r *WebhookService) VerifySignature(body []byte, headers http.Header, opts ...option.RequestOption) error {
	return r.VerifySignatureWithTolerance(body, headers, 5*time.Minute, opts...)
}

// VerifySignatureWithTolerance validates whether or not the webhook payload was sent by OpenAI.
// An error will be raised if the webhook signature is invalid.
// tolerance specifies the maximum age of the webhook.
func (r *WebhookService) VerifySignatureWithTolerance(body []byte, headers http.Header, tolerance time.Duration, opts ...option.RequestOption) error {
	return r.VerifySignatureWithToleranceAndTime(body, headers, tolerance, time.Now(), opts...)
}

// VerifySignatureWithToleranceAndTime validates whether or not the webhook payload was sent by OpenAI.
// An error will be raised if the webhook signature is invalid.
// tolerance specifies the maximum age of the webhook.
// now allows specifying the current time for testing purposes.
func (r *WebhookService) VerifySignatureWithToleranceAndTime(body []byte, headers http.Header, tolerance time.Duration, now time.Time, opts ...option.RequestOption) error {
	return verifyWebhookSignatureWithToleranceAndTime(r, body, headers, tolerance, now, opts...)
}

// Sent when an agent environment expires and can no longer resume from a snapshot.
type AgentEnvironmentExpiredWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Identifies the environment whose lifecycle changed.
	Data AgentEnvironmentExpiredWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.environment.expired`.
	Type constant.AgentEnvironmentExpired `json:"type" default:"agent.environment.expired"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEnvironmentExpiredWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentEnvironmentExpiredWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the environment whose lifecycle changed.
type AgentEnvironmentExpiredWebhookEventData struct {
	// The ID of the environment.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEnvironmentExpiredWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentEnvironmentExpiredWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when setup fails for a prewarmed OpenAI-hosted environment before it is
// attached to a session.
type AgentEnvironmentFailedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Identifies the environment whose lifecycle changed.
	Data AgentEnvironmentFailedWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.environment.failed`.
	Type constant.AgentEnvironmentFailed `json:"type" default:"agent.environment.failed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEnvironmentFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentEnvironmentFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the environment whose lifecycle changed.
type AgentEnvironmentFailedWebhookEventData struct {
	// The ID of the environment.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEnvironmentFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentEnvironmentFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when a prewarmed OpenAI-hosted environment finishes setup before being
// attached to a session.
type AgentEnvironmentReadyWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Identifies the environment whose lifecycle changed.
	Data AgentEnvironmentReadyWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.environment.ready`.
	Type constant.AgentEnvironmentReady `json:"type" default:"agent.environment.ready"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEnvironmentReadyWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentEnvironmentReadyWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the environment whose lifecycle changed.
type AgentEnvironmentReadyWebhookEventData struct {
	// The ID of the environment.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEnvironmentReadyWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentEnvironmentReadyWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an agent environment is suspended and can resume from a snapshot.
type AgentEnvironmentSuspendedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Identifies the environment whose lifecycle changed.
	Data AgentEnvironmentSuspendedWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.environment.suspended`.
	Type constant.AgentEnvironmentSuspended `json:"type" default:"agent.environment.suspended"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEnvironmentSuspendedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentEnvironmentSuspendedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the environment whose lifecycle changed.
type AgentEnvironmentSuspendedWebhookEventData struct {
	// The ID of the environment.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentEnvironmentSuspendedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentEnvironmentSuspendedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an agent session requires an action. Retrieve the session for action
// details.
type AgentSessionActionRequiredWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64                                      `json:"created_at" api:"required" format:"unixtime"`
	Data      AgentSessionActionRequiredWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.session.action_required`.
	Type constant.AgentSessionActionRequired `json:"type" default:"agent.session.action_required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionActionRequiredWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionActionRequiredWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentSessionActionRequiredWebhookEventData struct {
	// The ID of the session.
	ID string `json:"id" api:"required"`
	// The action type. Retrieve the session for action details.
	RequiredAction AgentSessionActionRequiredWebhookEventDataRequiredAction `json:"required_action" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		RequiredAction respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionActionRequiredWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionActionRequiredWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The action type. Retrieve the session for action details.
type AgentSessionActionRequiredWebhookEventDataRequiredAction struct {
	// Any of "computer_use_approval_request", "mcp_approval_request", "function_call",
	// "environment_connection".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionActionRequiredWebhookEventDataRequiredAction) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionActionRequiredWebhookEventDataRequiredAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an agent requests an asynchronous action. The session continues
// running. For a function call, use the turn and call IDs in
// `data.requested_action` to retrieve the function name and arguments.
type AgentSessionAsyncActionRequestedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64                                            `json:"created_at" api:"required" format:"unixtime"`
	Data      AgentSessionAsyncActionRequestedWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.session.async_action_requested`.
	Type constant.AgentSessionAsyncActionRequested `json:"type" default:"agent.session.async_action_requested"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionAsyncActionRequestedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionAsyncActionRequestedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentSessionAsyncActionRequestedWebhookEventData struct {
	// The ID of the session.
	ID              string                                                          `json:"id" api:"required"`
	RequestedAction AgentSessionAsyncActionRequestedWebhookEventDataRequestedAction `json:"requested_action" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		RequestedAction respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionAsyncActionRequestedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionAsyncActionRequestedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentSessionAsyncActionRequestedWebhookEventDataRequestedAction struct {
	// The ID of the async function call. Match it against the function calls in the
	// turn items.
	CallID string `json:"call_id" api:"required"`
	// The ID of the turn that issued the async function call.
	TurnID string                `json:"turn_id" api:"required"`
	Type   constant.FunctionCall `json:"type" default:"function_call"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallID      respjson.Field
		TurnID      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionAsyncActionRequestedWebhookEventDataRequestedAction) RawJSON() string {
	return r.JSON.raw
}
func (r *AgentSessionAsyncActionRequestedWebhookEventDataRequestedAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an agent session is created.
type AgentSessionCreatedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64                               `json:"created_at" api:"required" format:"unixtime"`
	Data      AgentSessionCreatedWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.session.created`.
	Type constant.AgentSessionCreated `json:"type" default:"agent.session.created"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionCreatedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionCreatedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentSessionCreatedWebhookEventData struct {
	// The ID of the session.
	ID string `json:"id" api:"required"`
	// The environment type: `none`, `openai_hosted`, or `self_hosted`.
	EnvironmentType string                                     `json:"environment_type" api:"required"`
	Connect         AgentSessionCreatedWebhookEventDataConnect `json:"connect"`
	// The ID of the environment, when one exists.
	EnvironmentID string `json:"environment_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		EnvironmentType respjson.Field
		Connect         respjson.Field
		EnvironmentID   respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionCreatedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionCreatedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentSessionCreatedWebhookEventDataConnect struct {
	// The URL used to connect the self-hosted environment.
	RemoteURL string `json:"remote_url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		RemoteURL   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionCreatedWebhookEventDataConnect) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionCreatedWebhookEventDataConnect) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an agent session fails.
type AgentSessionFailedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64                              `json:"created_at" api:"required" format:"unixtime"`
	Data      AgentSessionFailedWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.session.failed`.
	Type constant.AgentSessionFailed `json:"type" default:"agent.session.failed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentSessionFailedWebhookEventData struct {
	// The ID of the session.
	ID string `json:"id" api:"required"`
	// The environment type: `none`, `openai_hosted`, or `self_hosted`.
	EnvironmentType string `json:"environment_type" api:"required"`
	// The ID of the environment, when one exists.
	EnvironmentID string `json:"environment_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		EnvironmentType respjson.Field
		EnvironmentID   respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an agent session becomes idle.
type AgentSessionIdleWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64                            `json:"created_at" api:"required" format:"unixtime"`
	Data      AgentSessionIdleWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.session.idle`.
	Type constant.AgentSessionIdle `json:"type" default:"agent.session.idle"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionIdleWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionIdleWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentSessionIdleWebhookEventData struct {
	// The ID of the session.
	ID string `json:"id" api:"required"`
	// The environment type: `none`, `openai_hosted`, or `self_hosted`.
	EnvironmentType string `json:"environment_type" api:"required"`
	// The ID of the environment, when one exists.
	EnvironmentID string `json:"environment_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		EnvironmentType respjson.Field
		EnvironmentID   respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionIdleWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionIdleWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an agent session enters the in-progress state.
type AgentSessionInProgressWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp, in seconds, when the event was created.
	CreatedAt int64                                  `json:"created_at" api:"required" format:"unixtime"`
	Data      AgentSessionInProgressWebhookEventData `json:"data" api:"required"`
	// The object type. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The event type. Always `agent.session.in_progress`.
	Type constant.AgentSessionInProgress `json:"type" default:"agent.session.in_progress"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionInProgressWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionInProgressWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentSessionInProgressWebhookEventData struct {
	// The ID of the session.
	ID string `json:"id" api:"required"`
	// The environment type: `none`, `openai_hosted`, or `self_hosted`.
	EnvironmentType string `json:"environment_type" api:"required"`
	// The ID of the environment, when one exists.
	EnvironmentID string `json:"environment_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		EnvironmentType respjson.Field
		EnvironmentID   respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentSessionInProgressWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *AgentSessionInProgressWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when a batch API request has been cancelled.
type BatchCancelledWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the batch API request was cancelled.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data BatchCancelledWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `batch.cancelled`.
	Type constant.BatchCancelled `json:"type" default:"batch.cancelled"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object BatchCancelledWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchCancelledWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *BatchCancelledWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type BatchCancelledWebhookEventData struct {
	// The unique ID of the batch API request.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchCancelledWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *BatchCancelledWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type BatchCancelledWebhookEventObject string

const (
	BatchCancelledWebhookEventObjectEvent BatchCancelledWebhookEventObject = "event"
)

// Sent when a batch API request has been completed.
type BatchCompletedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the batch API request was completed.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data BatchCompletedWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `batch.completed`.
	Type constant.BatchCompleted `json:"type" default:"batch.completed"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object BatchCompletedWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchCompletedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *BatchCompletedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type BatchCompletedWebhookEventData struct {
	// The unique ID of the batch API request.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchCompletedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *BatchCompletedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type BatchCompletedWebhookEventObject string

const (
	BatchCompletedWebhookEventObjectEvent BatchCompletedWebhookEventObject = "event"
)

// Sent when a batch API request has expired.
type BatchExpiredWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the batch API request expired.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data BatchExpiredWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `batch.expired`.
	Type constant.BatchExpired `json:"type" default:"batch.expired"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object BatchExpiredWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchExpiredWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *BatchExpiredWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type BatchExpiredWebhookEventData struct {
	// The unique ID of the batch API request.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchExpiredWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *BatchExpiredWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type BatchExpiredWebhookEventObject string

const (
	BatchExpiredWebhookEventObjectEvent BatchExpiredWebhookEventObject = "event"
)

// Sent when a batch API request has failed.
type BatchFailedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the batch API request failed.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data BatchFailedWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `batch.failed`.
	Type constant.BatchFailed `json:"type" default:"batch.failed"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object BatchFailedWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *BatchFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type BatchFailedWebhookEventData struct {
	// The unique ID of the batch API request.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *BatchFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type BatchFailedWebhookEventObject string

const (
	BatchFailedWebhookEventObjectEvent BatchFailedWebhookEventObject = "event"
)

type DeletedWebhookEndpoint struct {
	// The ID of the deleted webhook endpoint.
	ID string `json:"id" api:"required"`
	// Whether the endpoint was deleted.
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
func (r DeletedWebhookEndpoint) RawJSON() string { return r.JSON.raw }
func (r *DeletedWebhookEndpoint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an eval run has been canceled.
type EvalRunCanceledWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the eval run was canceled.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data EvalRunCanceledWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `eval.run.canceled`.
	Type constant.EvalRunCanceled `json:"type" default:"eval.run.canceled"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object EvalRunCanceledWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EvalRunCanceledWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *EvalRunCanceledWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type EvalRunCanceledWebhookEventData struct {
	// The unique ID of the eval run.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EvalRunCanceledWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *EvalRunCanceledWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type EvalRunCanceledWebhookEventObject string

const (
	EvalRunCanceledWebhookEventObjectEvent EvalRunCanceledWebhookEventObject = "event"
)

// Sent when an eval run has failed.
type EvalRunFailedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the eval run failed.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data EvalRunFailedWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `eval.run.failed`.
	Type constant.EvalRunFailed `json:"type" default:"eval.run.failed"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object EvalRunFailedWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EvalRunFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *EvalRunFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type EvalRunFailedWebhookEventData struct {
	// The unique ID of the eval run.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EvalRunFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *EvalRunFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type EvalRunFailedWebhookEventObject string

const (
	EvalRunFailedWebhookEventObjectEvent EvalRunFailedWebhookEventObject = "event"
)

// Sent when an eval run has succeeded.
type EvalRunSucceededWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the eval run succeeded.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data EvalRunSucceededWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `eval.run.succeeded`.
	Type constant.EvalRunSucceeded `json:"type" default:"eval.run.succeeded"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object EvalRunSucceededWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EvalRunSucceededWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *EvalRunSucceededWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type EvalRunSucceededWebhookEventData struct {
	// The unique ID of the eval run.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EvalRunSucceededWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *EvalRunSucceededWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type EvalRunSucceededWebhookEventObject string

const (
	EvalRunSucceededWebhookEventObjectEvent EvalRunSucceededWebhookEventObject = "event"
)

// Sent when a fine-tuning job has been cancelled.
type FineTuningJobCancelledWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the fine-tuning job was cancelled.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data FineTuningJobCancelledWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `fine_tuning.job.cancelled`.
	Type constant.FineTuningJobCancelled `json:"type" default:"fine_tuning.job.cancelled"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object FineTuningJobCancelledWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FineTuningJobCancelledWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *FineTuningJobCancelledWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type FineTuningJobCancelledWebhookEventData struct {
	// The unique ID of the fine-tuning job.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FineTuningJobCancelledWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *FineTuningJobCancelledWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type FineTuningJobCancelledWebhookEventObject string

const (
	FineTuningJobCancelledWebhookEventObjectEvent FineTuningJobCancelledWebhookEventObject = "event"
)

// Sent when a fine-tuning job has failed.
type FineTuningJobFailedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the fine-tuning job failed.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data FineTuningJobFailedWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `fine_tuning.job.failed`.
	Type constant.FineTuningJobFailed `json:"type" default:"fine_tuning.job.failed"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object FineTuningJobFailedWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FineTuningJobFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *FineTuningJobFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type FineTuningJobFailedWebhookEventData struct {
	// The unique ID of the fine-tuning job.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FineTuningJobFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *FineTuningJobFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type FineTuningJobFailedWebhookEventObject string

const (
	FineTuningJobFailedWebhookEventObjectEvent FineTuningJobFailedWebhookEventObject = "event"
)

// Sent when a fine-tuning job has succeeded.
type FineTuningJobSucceededWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the fine-tuning job succeeded.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data FineTuningJobSucceededWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `fine_tuning.job.succeeded`.
	Type constant.FineTuningJobSucceeded `json:"type" default:"fine_tuning.job.succeeded"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object FineTuningJobSucceededWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FineTuningJobSucceededWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *FineTuningJobSucceededWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type FineTuningJobSucceededWebhookEventData struct {
	// The unique ID of the fine-tuning job.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FineTuningJobSucceededWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *FineTuningJobSucceededWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type FineTuningJobSucceededWebhookEventObject string

const (
	FineTuningJobSucceededWebhookEventObjectEvent FineTuningJobSucceededWebhookEventObject = "event"
)

// Sent when a health alert is resolved. Retrieve the notification using `data.id`
// and an organization Admin API key.
type HealthAlertResolvedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the event was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data HealthAlertResolvedWebhookEventData `json:"data" api:"required"`
	// The object of the event. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The type of the event. Always `health.alert.resolved`.
	Type constant.HealthAlertResolved `json:"type" default:"health.alert.resolved"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertResolvedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertResolvedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type HealthAlertResolvedWebhookEventData struct {
	// The ID of the immutable health alert notification.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertResolvedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertResolvedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when a health alert is triggered. Retrieve the notification using `data.id`
// and an organization Admin API key.
type HealthAlertTriggeredWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the event was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data HealthAlertTriggeredWebhookEventData `json:"data" api:"required"`
	// The object of the event. Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// The type of the event. Always `health.alert.triggered`.
	Type constant.HealthAlertTriggered `json:"type" default:"health.alert.triggered"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertTriggeredWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertTriggeredWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type HealthAlertTriggeredWebhookEventData struct {
	// The ID of the immutable health alert notification.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HealthAlertTriggeredWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *HealthAlertTriggeredWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Deprecated: use `live.transport.incoming`. Retained for existing subscriptions
// during migration; new subscriptions to this event are not allowed. Sent when an
// incoming API SIP session is available for Live acceptance. The same pending
// session can also emit `realtime.call.incoming`; the first successful Realtime or
// Live accept endpoint selects the runtime surface.
type LiveCallIncomingWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the event was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data LiveCallIncomingWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `live.call.incoming`.
	Type constant.LiveCallIncoming `json:"type" default:"live.call.incoming"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object LiveCallIncomingWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LiveCallIncomingWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *LiveCallIncomingWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type LiveCallIncomingWebhookEventData struct {
	// The `live_...` ID of the pending SIP session. Pass this value unchanged to Live
	// call controls and sideband connections. The corresponding
	// `realtime.call.incoming` event uses a separate `rtc_...` call ID.
	SessionID string `json:"session_id" api:"required"`
	// Headers from the SIP INVITE, excluding SIP authorization headers. Retained
	// names, values, repeated entries, and order are preserved. Treat these values as
	// untrusted call metadata.
	SipHeaders []LiveCallIncomingWebhookEventDataSipHeader `json:"sip_headers" api:"required"`
	// Media protection selected on the SIP leg during SDP negotiation. `srtp`
	// indicates SRTP; `rtp` indicates unencrypted RTP. Omitted when unknown. This does
	// not describe SIP signaling security or confirm that media has flowed. Clients
	// should handle unrecognized values as unknown.
	SipMediaSecurity string `json:"sip_media_security"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SessionID        respjson.Field
		SipHeaders       respjson.Field
		SipMediaSecurity respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LiveCallIncomingWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *LiveCallIncomingWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A header from the SIP Invite.
type LiveCallIncomingWebhookEventDataSipHeader struct {
	// Name of the SIP Header.
	Name string `json:"name" api:"required"`
	// Value of the SIP Header.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LiveCallIncomingWebhookEventDataSipHeader) RawJSON() string { return r.JSON.raw }
func (r *LiveCallIncomingWebhookEventDataSipHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type LiveCallIncomingWebhookEventObject string

const (
	LiveCallIncomingWebhookEventObjectEvent LiveCallIncomingWebhookEventObject = "event"
)

// Sent when a direct Live WebRTC session is created or an Instant Connect session
// activates. Use its session ID to attach a sideband observer.
type LiveTransportConnectedWebhookEvent struct {
	// The webhook event ID.
	ID string `json:"id" api:"required"`
	// Unix time in seconds when the event was created.
	CreatedAt int64                                  `json:"created_at" api:"required" format:"unixtime"`
	Data      LiveTransportConnectedWebhookEventData `json:"data" api:"required"`
	Object    constant.Event                         `json:"object" default:"event"`
	Type      constant.LiveTransportConnected        `json:"type" default:"live.transport.connected"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LiveTransportConnectedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *LiveTransportConnectedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LiveTransportConnectedWebhookEventData struct {
	// The Live session ID to use with the sideband attach endpoint.
	SessionID string `json:"session_id" api:"required"`
	// The session transport.
	//
	// Any of "webrtc".
	Type string `json:"type" api:"required"`
	// Opaque application data supplied on the activated Instant Connect ticket.
	App map[string]any `json:"app"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SessionID   respjson.Field
		Type        respjson.Field
		App         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LiveTransportConnectedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *LiveTransportConnectedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an incoming API SIP session is available for Live acceptance. The same
// pending session can also emit `realtime.call.incoming`; the first successful
// Realtime or Live accept endpoint selects the runtime surface.
type LiveTransportIncomingWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the event was created.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data LiveTransportIncomingWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `live.transport.incoming`.
	Type constant.LiveTransportIncoming `json:"type" default:"live.transport.incoming"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object LiveTransportIncomingWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LiveTransportIncomingWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *LiveTransportIncomingWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type LiveTransportIncomingWebhookEventData struct {
	// The `live_...` ID of the pending SIP session. Forward this value unchanged when
	// accepting or rejecting the call through the Live API.
	SessionID string `json:"session_id" api:"required"`
	// Headers from the SIP INVITE, excluding SIP authorization headers. Retained
	// names, values, repeated entries, and order are preserved. Treat these values as
	// untrusted call metadata.
	SipHeaders []LiveTransportIncomingWebhookEventDataSipHeader `json:"sip_headers" api:"required"`
	// The incoming transport type. Always `sip`.
	Type constant.Sip `json:"type" default:"sip"`
	// Media protection selected on the SIP leg during SDP negotiation. `srtp`
	// indicates SRTP; `rtp` indicates unencrypted RTP. Omitted when unknown. This does
	// not describe SIP signaling security or confirm that media has flowed. Clients
	// should handle unrecognized values as unknown.
	SipMediaSecurity string `json:"sip_media_security"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SessionID        respjson.Field
		SipHeaders       respjson.Field
		Type             respjson.Field
		SipMediaSecurity respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LiveTransportIncomingWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *LiveTransportIncomingWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A header from the SIP Invite.
type LiveTransportIncomingWebhookEventDataSipHeader struct {
	// Name of the SIP Header.
	Name string `json:"name" api:"required"`
	// Value of the SIP Header.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LiveTransportIncomingWebhookEventDataSipHeader) RawJSON() string { return r.JSON.raw }
func (r *LiveTransportIncomingWebhookEventDataSipHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type LiveTransportIncomingWebhookEventObject string

const (
	LiveTransportIncomingWebhookEventObjectEvent LiveTransportIncomingWebhookEventObject = "event"
)

// Sent when an incoming API SIP session is available for Realtime acceptance. The
// same pending session can also emit `live.transport.incoming`; the first
// successful Realtime or Live accept endpoint selects the runtime surface.
type RealtimeCallIncomingWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the model response was completed.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data RealtimeCallIncomingWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `realtime.call.incoming`.
	Type constant.RealtimeCallIncoming `json:"type" default:"realtime.call.incoming"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object RealtimeCallIncomingWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RealtimeCallIncomingWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *RealtimeCallIncomingWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type RealtimeCallIncomingWebhookEventData struct {
	// The ID of the pending SIP call. Pass this value unchanged when accepting or
	// rejecting the call through the Realtime API. For the Live API, use the
	// `session_id` from `live.transport.incoming` instead.
	CallID string `json:"call_id" api:"required"`
	// Headers from the SIP INVITE, excluding SIP authorization headers. Retained
	// names, values, repeated entries, and order are preserved. Treat these values as
	// untrusted call metadata.
	SipHeaders []RealtimeCallIncomingWebhookEventDataSipHeader `json:"sip_headers" api:"required"`
	// Media protection selected on the SIP leg during SDP negotiation. `srtp`
	// indicates SRTP; `rtp` indicates unencrypted RTP. Omitted when unknown. This does
	// not describe SIP signaling security or confirm that media has flowed. Clients
	// should handle unrecognized values as unknown.
	SipMediaSecurity string `json:"sip_media_security"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallID           respjson.Field
		SipHeaders       respjson.Field
		SipMediaSecurity respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RealtimeCallIncomingWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *RealtimeCallIncomingWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A header from the SIP Invite.
type RealtimeCallIncomingWebhookEventDataSipHeader struct {
	// Name of the SIP Header.
	Name string `json:"name" api:"required"`
	// Value of the SIP Header.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RealtimeCallIncomingWebhookEventDataSipHeader) RawJSON() string { return r.JSON.raw }
func (r *RealtimeCallIncomingWebhookEventDataSipHeader) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type RealtimeCallIncomingWebhookEventObject string

const (
	RealtimeCallIncomingWebhookEventObjectEvent RealtimeCallIncomingWebhookEventObject = "event"
)

// Sent when a background response has been cancelled.
type ResponseCancelledWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the model response was cancelled.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data ResponseCancelledWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `response.cancelled`.
	Type constant.ResponseCancelled `json:"type" default:"response.cancelled"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object ResponseCancelledWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseCancelledWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ResponseCancelledWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type ResponseCancelledWebhookEventData struct {
	// The unique ID of the model response.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseCancelledWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *ResponseCancelledWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type ResponseCancelledWebhookEventObject string

const (
	ResponseCancelledWebhookEventObjectEvent ResponseCancelledWebhookEventObject = "event"
)

// Sent when a background response has been completed.
type ResponseCompletedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the model response was completed.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data ResponseCompletedWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `response.completed`.
	Type constant.ResponseCompleted `json:"type" default:"response.completed"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object ResponseCompletedWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseCompletedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ResponseCompletedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type ResponseCompletedWebhookEventData struct {
	// The unique ID of the model response.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseCompletedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *ResponseCompletedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type ResponseCompletedWebhookEventObject string

const (
	ResponseCompletedWebhookEventObjectEvent ResponseCompletedWebhookEventObject = "event"
)

// Sent when a background response has failed.
type ResponseFailedWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the model response failed.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data ResponseFailedWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `response.failed`.
	Type constant.ResponseFailed `json:"type" default:"response.failed"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object ResponseFailedWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseFailedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ResponseFailedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type ResponseFailedWebhookEventData struct {
	// The unique ID of the model response.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseFailedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *ResponseFailedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type ResponseFailedWebhookEventObject string

const (
	ResponseFailedWebhookEventObjectEvent ResponseFailedWebhookEventObject = "event"
)

// Sent when a background response has been interrupted.
type ResponseIncompleteWebhookEvent struct {
	// The unique ID of the event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp (in seconds) of when the model response was interrupted.
	CreatedAt int64 `json:"created_at" api:"required" format:"unixtime"`
	// Event data payload.
	Data ResponseIncompleteWebhookEventData `json:"data" api:"required"`
	// The type of the event. Always `response.incomplete`.
	Type constant.ResponseIncomplete `json:"type" default:"response.incomplete"`
	// The object of the event. Always `event`.
	//
	// Any of "event".
	Object ResponseIncompleteWebhookEventObject `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Type        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseIncompleteWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *ResponseIncompleteWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Event data payload.
type ResponseIncompleteWebhookEventData struct {
	// The unique ID of the model response.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ResponseIncompleteWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *ResponseIncompleteWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The object of the event. Always `event`.
type ResponseIncompleteWebhookEventObject string

const (
	ResponseIncompleteWebhookEventObjectEvent ResponseIncompleteWebhookEventObject = "event"
)

// Sent when an approved safety alert is available for an API project.
type SafetyAlertCreatedWebhookEvent struct {
	// The unique ID of the webhook event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp in seconds when the event was created.
	CreatedAt int64                              `json:"created_at" api:"required" format:"unixtime"`
	Data      SafetyAlertCreatedWebhookEventData `json:"data" api:"required"`
	// Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// Always `safety.alert.created`.
	Type constant.SafetyAlertCreated `json:"type" default:"safety.alert.created"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SafetyAlertCreatedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *SafetyAlertCreatedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SafetyAlertCreatedWebhookEventData struct {
	// The safety alert ID to pass to `GET /v1/safety/alerts/{id}`.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SafetyAlertCreatedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *SafetyAlertCreatedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when a deactivation is issued for a safety identifier in your organization.
type SafetyDeactivationIssuedWebhookEvent struct {
	// The unique ID of the webhook event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp in seconds when the event was created.
	CreatedAt int64                                    `json:"created_at" api:"required" format:"unixtime"`
	Data      SafetyDeactivationIssuedWebhookEventData `json:"data" api:"required"`
	// Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// Always `safety.deactivation_issued`.
	Type constant.SafetyDeactivationIssued `json:"type" default:"safety.deactivation_issued"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SafetyDeactivationIssuedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *SafetyDeactivationIssuedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SafetyDeactivationIssuedWebhookEventData struct {
	// The safety case ID to pass to `GET /v1/safety/cases/{id}`.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SafetyDeactivationIssuedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *SafetyDeactivationIssuedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when an approved safety alert is available for an enterprise workspace.
type SafetyOrgAlertCreatedWebhookEvent struct {
	// The unique ID of the webhook event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp in seconds when the event was created.
	CreatedAt int64                                 `json:"created_at" api:"required" format:"unixtime"`
	Data      SafetyOrgAlertCreatedWebhookEventData `json:"data" api:"required"`
	// Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// Always `safety.org_alert.created`.
	Type constant.SafetyOrgAlertCreated `json:"type" default:"safety.org_alert.created"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SafetyOrgAlertCreatedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *SafetyOrgAlertCreatedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SafetyOrgAlertCreatedWebhookEventData struct {
	// The safety alert ID to pass to `GET /v1/safety/alerts/{id}`.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SafetyOrgAlertCreatedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *SafetyOrgAlertCreatedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sent when a warning is issued for a safety identifier in your organization.
type SafetyWarningIssuedWebhookEvent struct {
	// The unique ID of the webhook event.
	ID string `json:"id" api:"required"`
	// The Unix timestamp in seconds when the event was created.
	CreatedAt int64                               `json:"created_at" api:"required" format:"unixtime"`
	Data      SafetyWarningIssuedWebhookEventData `json:"data" api:"required"`
	// Always `event`.
	Object constant.Event `json:"object" default:"event"`
	// Always `safety.warning_issued`.
	Type constant.SafetyWarningIssued `json:"type" default:"safety.warning_issued"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Data        respjson.Field
		Object      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SafetyWarningIssuedWebhookEvent) RawJSON() string { return r.JSON.raw }
func (r *SafetyWarningIssuedWebhookEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SafetyWarningIssuedWebhookEventData struct {
	// The safety case ID to pass to `GET /v1/safety/cases/{id}`.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SafetyWarningIssuedWebhookEventData) RawJSON() string { return r.JSON.raw }
func (r *SafetyWarningIssuedWebhookEventData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnion contains all possible properties and values from
// [AgentEnvironmentExpiredWebhookEvent], [AgentEnvironmentFailedWebhookEvent],
// [AgentEnvironmentReadyWebhookEvent], [AgentEnvironmentSuspendedWebhookEvent],
// [AgentSessionActionRequiredWebhookEvent],
// [AgentSessionAsyncActionRequestedWebhookEvent],
// [AgentSessionCreatedWebhookEvent], [AgentSessionFailedWebhookEvent],
// [AgentSessionIdleWebhookEvent], [AgentSessionInProgressWebhookEvent],
// [BatchCancelledWebhookEvent], [BatchCompletedWebhookEvent],
// [BatchExpiredWebhookEvent], [BatchFailedWebhookEvent],
// [EvalRunCanceledWebhookEvent], [EvalRunFailedWebhookEvent],
// [EvalRunSucceededWebhookEvent], [FineTuningJobCancelledWebhookEvent],
// [FineTuningJobFailedWebhookEvent], [FineTuningJobSucceededWebhookEvent],
// [HealthAlertResolvedWebhookEvent], [HealthAlertTriggeredWebhookEvent],
// [LiveCallIncomingWebhookEvent], [LiveTransportConnectedWebhookEvent],
// [LiveTransportIncomingWebhookEvent], [RealtimeCallIncomingWebhookEvent],
// [ResponseCancelledWebhookEvent], [ResponseCompletedWebhookEvent],
// [ResponseFailedWebhookEvent], [ResponseIncompleteWebhookEvent],
// [SafetyAlertCreatedWebhookEvent], [SafetyDeactivationIssuedWebhookEvent],
// [SafetyOrgAlertCreatedWebhookEvent], [SafetyWarningIssuedWebhookEvent].
//
// Use the [UnwrapWebhookEventUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type UnwrapWebhookEventUnion struct {
	ID        string `json:"id"`
	CreatedAt int64  `json:"created_at"`
	// This field is a union of [AgentEnvironmentExpiredWebhookEventData],
	// [AgentEnvironmentFailedWebhookEventData],
	// [AgentEnvironmentReadyWebhookEventData],
	// [AgentEnvironmentSuspendedWebhookEventData],
	// [AgentSessionActionRequiredWebhookEventData],
	// [AgentSessionAsyncActionRequestedWebhookEventData],
	// [AgentSessionCreatedWebhookEventData], [AgentSessionFailedWebhookEventData],
	// [AgentSessionIdleWebhookEventData], [AgentSessionInProgressWebhookEventData],
	// [BatchCancelledWebhookEventData], [BatchCompletedWebhookEventData],
	// [BatchExpiredWebhookEventData], [BatchFailedWebhookEventData],
	// [EvalRunCanceledWebhookEventData], [EvalRunFailedWebhookEventData],
	// [EvalRunSucceededWebhookEventData], [FineTuningJobCancelledWebhookEventData],
	// [FineTuningJobFailedWebhookEventData], [FineTuningJobSucceededWebhookEventData],
	// [HealthAlertResolvedWebhookEventData], [HealthAlertTriggeredWebhookEventData],
	// [LiveCallIncomingWebhookEventData], [LiveTransportConnectedWebhookEventData],
	// [LiveTransportIncomingWebhookEventData], [RealtimeCallIncomingWebhookEventData],
	// [ResponseCancelledWebhookEventData], [ResponseCompletedWebhookEventData],
	// [ResponseFailedWebhookEventData], [ResponseIncompleteWebhookEventData],
	// [SafetyAlertCreatedWebhookEventData],
	// [SafetyDeactivationIssuedWebhookEventData],
	// [SafetyOrgAlertCreatedWebhookEventData], [SafetyWarningIssuedWebhookEventData]
	Data UnwrapWebhookEventUnionData `json:"data"`
	// Any of "agent.environment.expired", "agent.environment.failed",
	// "agent.environment.ready", "agent.environment.suspended",
	// "agent.session.action_required", "agent.session.async_action_requested",
	// "agent.session.created", "agent.session.failed", "agent.session.idle",
	// "agent.session.in_progress", "batch.cancelled", "batch.completed",
	// "batch.expired", "batch.failed", "eval.run.canceled", "eval.run.failed",
	// "eval.run.succeeded", "fine_tuning.job.cancelled", "fine_tuning.job.failed",
	// "fine_tuning.job.succeeded", "health.alert.resolved", "health.alert.triggered",
	// "live.call.incoming", "live.transport.connected", "live.transport.incoming",
	// "realtime.call.incoming", "response.cancelled", "response.completed",
	// "response.failed", "response.incomplete", "safety.alert.created",
	// "safety.deactivation_issued", "safety.org_alert.created",
	// "safety.warning_issued".
	Type   string `json:"type"`
	Object string `json:"object"`
	JSON   struct {
		ID        respjson.Field
		CreatedAt respjson.Field
		Data      respjson.Field
		Type      respjson.Field
		Object    respjson.Field
		raw       string
	} `json:"-"`
}

// anyUnwrapWebhookEvent is implemented by each variant of
// [UnwrapWebhookEventUnion] to add type safety for the return type of
// [UnwrapWebhookEventUnion.AsAny]
type anyUnwrapWebhookEvent interface {
	implUnwrapWebhookEventUnion()
}

func (AgentEnvironmentExpiredWebhookEvent) implUnwrapWebhookEventUnion()          {}
func (AgentEnvironmentFailedWebhookEvent) implUnwrapWebhookEventUnion()           {}
func (AgentEnvironmentReadyWebhookEvent) implUnwrapWebhookEventUnion()            {}
func (AgentEnvironmentSuspendedWebhookEvent) implUnwrapWebhookEventUnion()        {}
func (AgentSessionActionRequiredWebhookEvent) implUnwrapWebhookEventUnion()       {}
func (AgentSessionAsyncActionRequestedWebhookEvent) implUnwrapWebhookEventUnion() {}
func (AgentSessionCreatedWebhookEvent) implUnwrapWebhookEventUnion()              {}
func (AgentSessionFailedWebhookEvent) implUnwrapWebhookEventUnion()               {}
func (AgentSessionIdleWebhookEvent) implUnwrapWebhookEventUnion()                 {}
func (AgentSessionInProgressWebhookEvent) implUnwrapWebhookEventUnion()           {}
func (BatchCancelledWebhookEvent) implUnwrapWebhookEventUnion()                   {}
func (BatchCompletedWebhookEvent) implUnwrapWebhookEventUnion()                   {}
func (BatchExpiredWebhookEvent) implUnwrapWebhookEventUnion()                     {}
func (BatchFailedWebhookEvent) implUnwrapWebhookEventUnion()                      {}
func (EvalRunCanceledWebhookEvent) implUnwrapWebhookEventUnion()                  {}
func (EvalRunFailedWebhookEvent) implUnwrapWebhookEventUnion()                    {}
func (EvalRunSucceededWebhookEvent) implUnwrapWebhookEventUnion()                 {}
func (FineTuningJobCancelledWebhookEvent) implUnwrapWebhookEventUnion()           {}
func (FineTuningJobFailedWebhookEvent) implUnwrapWebhookEventUnion()              {}
func (FineTuningJobSucceededWebhookEvent) implUnwrapWebhookEventUnion()           {}
func (HealthAlertResolvedWebhookEvent) implUnwrapWebhookEventUnion()              {}
func (HealthAlertTriggeredWebhookEvent) implUnwrapWebhookEventUnion()             {}
func (LiveCallIncomingWebhookEvent) implUnwrapWebhookEventUnion()                 {}
func (LiveTransportConnectedWebhookEvent) implUnwrapWebhookEventUnion()           {}
func (LiveTransportIncomingWebhookEvent) implUnwrapWebhookEventUnion()            {}
func (RealtimeCallIncomingWebhookEvent) implUnwrapWebhookEventUnion()             {}
func (ResponseCancelledWebhookEvent) implUnwrapWebhookEventUnion()                {}
func (ResponseCompletedWebhookEvent) implUnwrapWebhookEventUnion()                {}
func (ResponseFailedWebhookEvent) implUnwrapWebhookEventUnion()                   {}
func (ResponseIncompleteWebhookEvent) implUnwrapWebhookEventUnion()               {}
func (SafetyAlertCreatedWebhookEvent) implUnwrapWebhookEventUnion()               {}
func (SafetyDeactivationIssuedWebhookEvent) implUnwrapWebhookEventUnion()         {}
func (SafetyOrgAlertCreatedWebhookEvent) implUnwrapWebhookEventUnion()            {}
func (SafetyWarningIssuedWebhookEvent) implUnwrapWebhookEventUnion()              {}

// Use the following switch statement to find the correct variant
//
//	switch variant := UnwrapWebhookEventUnion.AsAny().(type) {
//	case webhooks.AgentEnvironmentExpiredWebhookEvent:
//	case webhooks.AgentEnvironmentFailedWebhookEvent:
//	case webhooks.AgentEnvironmentReadyWebhookEvent:
//	case webhooks.AgentEnvironmentSuspendedWebhookEvent:
//	case webhooks.AgentSessionActionRequiredWebhookEvent:
//	case webhooks.AgentSessionAsyncActionRequestedWebhookEvent:
//	case webhooks.AgentSessionCreatedWebhookEvent:
//	case webhooks.AgentSessionFailedWebhookEvent:
//	case webhooks.AgentSessionIdleWebhookEvent:
//	case webhooks.AgentSessionInProgressWebhookEvent:
//	case webhooks.BatchCancelledWebhookEvent:
//	case webhooks.BatchCompletedWebhookEvent:
//	case webhooks.BatchExpiredWebhookEvent:
//	case webhooks.BatchFailedWebhookEvent:
//	case webhooks.EvalRunCanceledWebhookEvent:
//	case webhooks.EvalRunFailedWebhookEvent:
//	case webhooks.EvalRunSucceededWebhookEvent:
//	case webhooks.FineTuningJobCancelledWebhookEvent:
//	case webhooks.FineTuningJobFailedWebhookEvent:
//	case webhooks.FineTuningJobSucceededWebhookEvent:
//	case webhooks.HealthAlertResolvedWebhookEvent:
//	case webhooks.HealthAlertTriggeredWebhookEvent:
//	case webhooks.LiveCallIncomingWebhookEvent:
//	case webhooks.LiveTransportConnectedWebhookEvent:
//	case webhooks.LiveTransportIncomingWebhookEvent:
//	case webhooks.RealtimeCallIncomingWebhookEvent:
//	case webhooks.ResponseCancelledWebhookEvent:
//	case webhooks.ResponseCompletedWebhookEvent:
//	case webhooks.ResponseFailedWebhookEvent:
//	case webhooks.ResponseIncompleteWebhookEvent:
//	case webhooks.SafetyAlertCreatedWebhookEvent:
//	case webhooks.SafetyDeactivationIssuedWebhookEvent:
//	case webhooks.SafetyOrgAlertCreatedWebhookEvent:
//	case webhooks.SafetyWarningIssuedWebhookEvent:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u UnwrapWebhookEventUnion) AsAny() anyUnwrapWebhookEvent {
	switch u.Type {
	case "agent.environment.expired":
		return u.AsAgentEnvironmentExpired()
	case "agent.environment.failed":
		return u.AsAgentEnvironmentFailed()
	case "agent.environment.ready":
		return u.AsAgentEnvironmentReady()
	case "agent.environment.suspended":
		return u.AsAgentEnvironmentSuspended()
	case "agent.session.action_required":
		return u.AsAgentSessionActionRequired()
	case "agent.session.async_action_requested":
		return u.AsAgentSessionAsyncActionRequested()
	case "agent.session.created":
		return u.AsAgentSessionCreated()
	case "agent.session.failed":
		return u.AsAgentSessionFailed()
	case "agent.session.idle":
		return u.AsAgentSessionIdle()
	case "agent.session.in_progress":
		return u.AsAgentSessionInProgress()
	case "batch.cancelled":
		return u.AsBatchCancelled()
	case "batch.completed":
		return u.AsBatchCompleted()
	case "batch.expired":
		return u.AsBatchExpired()
	case "batch.failed":
		return u.AsBatchFailed()
	case "eval.run.canceled":
		return u.AsEvalRunCanceled()
	case "eval.run.failed":
		return u.AsEvalRunFailed()
	case "eval.run.succeeded":
		return u.AsEvalRunSucceeded()
	case "fine_tuning.job.cancelled":
		return u.AsFineTuningJobCancelled()
	case "fine_tuning.job.failed":
		return u.AsFineTuningJobFailed()
	case "fine_tuning.job.succeeded":
		return u.AsFineTuningJobSucceeded()
	case "health.alert.resolved":
		return u.AsHealthAlertResolved()
	case "health.alert.triggered":
		return u.AsHealthAlertTriggered()
	case "live.call.incoming":
		return u.AsLiveCallIncoming()
	case "live.transport.connected":
		return u.AsLiveTransportConnected()
	case "live.transport.incoming":
		return u.AsLiveTransportIncoming()
	case "realtime.call.incoming":
		return u.AsRealtimeCallIncoming()
	case "response.cancelled":
		return u.AsResponseCancelled()
	case "response.completed":
		return u.AsResponseCompleted()
	case "response.failed":
		return u.AsResponseFailed()
	case "response.incomplete":
		return u.AsResponseIncomplete()
	case "safety.alert.created":
		return u.AsSafetyAlertCreated()
	case "safety.deactivation_issued":
		return u.AsSafetyDeactivationIssued()
	case "safety.org_alert.created":
		return u.AsSafetyOrgAlertCreated()
	case "safety.warning_issued":
		return u.AsSafetyWarningIssued()
	}
	return nil
}

func (u UnwrapWebhookEventUnion) AsAgentEnvironmentExpired() (v AgentEnvironmentExpiredWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentEnvironmentFailed() (v AgentEnvironmentFailedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentEnvironmentReady() (v AgentEnvironmentReadyWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentEnvironmentSuspended() (v AgentEnvironmentSuspendedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentSessionActionRequired() (v AgentSessionActionRequiredWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentSessionAsyncActionRequested() (v AgentSessionAsyncActionRequestedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentSessionCreated() (v AgentSessionCreatedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentSessionFailed() (v AgentSessionFailedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentSessionIdle() (v AgentSessionIdleWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsAgentSessionInProgress() (v AgentSessionInProgressWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsBatchCancelled() (v BatchCancelledWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsBatchCompleted() (v BatchCompletedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsBatchExpired() (v BatchExpiredWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsBatchFailed() (v BatchFailedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsEvalRunCanceled() (v EvalRunCanceledWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsEvalRunFailed() (v EvalRunFailedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsEvalRunSucceeded() (v EvalRunSucceededWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsFineTuningJobCancelled() (v FineTuningJobCancelledWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsFineTuningJobFailed() (v FineTuningJobFailedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsFineTuningJobSucceeded() (v FineTuningJobSucceededWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsHealthAlertResolved() (v HealthAlertResolvedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsHealthAlertTriggered() (v HealthAlertTriggeredWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsLiveCallIncoming() (v LiveCallIncomingWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsLiveTransportConnected() (v LiveTransportConnectedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsLiveTransportIncoming() (v LiveTransportIncomingWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsRealtimeCallIncoming() (v RealtimeCallIncomingWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsResponseCancelled() (v ResponseCancelledWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsResponseCompleted() (v ResponseCompletedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsResponseFailed() (v ResponseFailedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsResponseIncomplete() (v ResponseIncompleteWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsSafetyAlertCreated() (v SafetyAlertCreatedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsSafetyDeactivationIssued() (v SafetyDeactivationIssuedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsSafetyOrgAlertCreated() (v SafetyOrgAlertCreatedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u UnwrapWebhookEventUnion) AsSafetyWarningIssued() (v SafetyWarningIssuedWebhookEvent) {
	_ = apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u UnwrapWebhookEventUnion) RawJSON() string { return u.JSON.raw }

func (r *UnwrapWebhookEventUnion) UnmarshalJSON(data []byte) error {
	if err := apijson.UnmarshalRoot(data, r); err != nil {
		return err
	}
	if wireType := gjson.GetBytes(data, apijson.EscapeSJSONKey("type")); wireType.Type == gjson.String {
		switch wireType.Str {
		case "live.transport.connected":
			// Keep the wire value for JSON encoding and caller edits.
			r.Data.JSON.Type = respjson.Field{}
		}
	}
	return nil
}

// UnwrapWebhookEventUnionData is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionData provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
type UnwrapWebhookEventUnionData struct {
	ID string `json:"id"`
	// This field is from variant [AgentSessionActionRequiredWebhookEventData].
	RequiredAction AgentSessionActionRequiredWebhookEventDataRequiredAction `json:"required_action"`
	// This field is from variant [AgentSessionAsyncActionRequestedWebhookEventData].
	RequestedAction AgentSessionAsyncActionRequestedWebhookEventDataRequestedAction `json:"requested_action"`
	EnvironmentType string                                                          `json:"environment_type"`
	// This field is from variant [AgentSessionCreatedWebhookEventData].
	Connect       AgentSessionCreatedWebhookEventDataConnect `json:"connect"`
	EnvironmentID string                                     `json:"environment_id"`
	SessionID     string                                     `json:"session_id"`
	// This field is a union of [[]LiveCallIncomingWebhookEventDataSipHeader],
	// [[]LiveTransportIncomingWebhookEventDataSipHeader],
	// [[]RealtimeCallIncomingWebhookEventDataSipHeader]
	SipHeaders       UnwrapWebhookEventUnionDataSipHeaders `json:"sip_headers"`
	SipMediaSecurity string                                `json:"sip_media_security"`
	// This field is from variant [LiveTransportConnectedWebhookEventData].
	App map[string]any `json:"app"`
	// This field is from variant [LiveTransportIncomingWebhookEventData].
	// Check JSON.Type.Valid() for projected presence. Excluded variants retain the
	// wire value for JSON encoding.
	Type constant.Sip `json:"type"`
	// This field is from variant [RealtimeCallIncomingWebhookEventData].
	CallID string `json:"call_id"`
	JSON   struct {
		ID               respjson.Field
		RequiredAction   respjson.Field
		RequestedAction  respjson.Field
		EnvironmentType  respjson.Field
		Connect          respjson.Field
		EnvironmentID    respjson.Field
		SessionID        respjson.Field
		SipHeaders       respjson.Field
		SipMediaSecurity respjson.Field
		App              respjson.Field
		Type             respjson.Field
		CallID           respjson.Field
		raw              string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// UnwrapWebhookEventUnionDataSipHeaders is an implicit subunion of
// [UnwrapWebhookEventUnion]. UnwrapWebhookEventUnionDataSipHeaders provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [UnwrapWebhookEventUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfLiveCallIncomingWebhookEventDataSipHeaders
// OfLiveTransportIncomingWebhookEventDataSipHeaders
// OfRealtimeCallIncomingWebhookEventDataSipHeaders]
type UnwrapWebhookEventUnionDataSipHeaders struct {
	// This field will be present if the value is a
	// [[]LiveCallIncomingWebhookEventDataSipHeader] instead of an object.
	OfLiveCallIncomingWebhookEventDataSipHeaders []LiveCallIncomingWebhookEventDataSipHeader `json:",inline"`
	// This field will be present if the value is a
	// [[]LiveTransportIncomingWebhookEventDataSipHeader] instead of an object.
	OfLiveTransportIncomingWebhookEventDataSipHeaders []LiveTransportIncomingWebhookEventDataSipHeader `json:",inline"`
	// This field will be present if the value is a
	// [[]RealtimeCallIncomingWebhookEventDataSipHeader] instead of an object.
	OfRealtimeCallIncomingWebhookEventDataSipHeaders []RealtimeCallIncomingWebhookEventDataSipHeader `json:",inline"`
	JSON                                             struct {
		OfLiveCallIncomingWebhookEventDataSipHeaders      respjson.Field
		OfLiveTransportIncomingWebhookEventDataSipHeaders respjson.Field
		OfRealtimeCallIncomingWebhookEventDataSipHeaders  respjson.Field
		raw                                               string
	} `json:"-"`
}

func (r *UnwrapWebhookEventUnionDataSipHeaders) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookEndpoint struct {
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
	// The HTTPS URL that receives webhook deliveries.
	URL string `json:"url" api:"required"`
	// The Unix timestamp of the last endpoint configuration or signing-secret change.
	// Initialized at creation; tests and unchanged updates do not advance it.
	UpdatedAt int64 `json:"updated_at" format:"unixtime"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		CreatedAt         respjson.Field
		EventTypes        respjson.Field
		Name              respjson.Field
		Object            respjson.Field
		SigningSecretHint respjson.Field
		URL               respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookEndpoint) RawJSON() string { return r.JSON.raw }
func (r *WebhookEndpoint) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookEndpointList struct {
	// The webhook endpoints in this page.
	Data []WebhookEndpoint `json:"data" api:"required"`
	// The ID of the first endpoint in this page.
	FirstID string `json:"first_id" api:"required"`
	// Whether more webhook endpoints are available.
	HasMore bool `json:"has_more" api:"required"`
	// The ID of the last endpoint in this page.
	LastID string `json:"last_id" api:"required"`
	// The object type, which is always list.
	Object constant.List `json:"object" default:"list"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		FirstID     respjson.Field
		HasMore     respjson.Field
		LastID      respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookEndpointList) RawJSON() string { return r.JSON.raw }
func (r *WebhookEndpointList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookEndpointTestResult struct {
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
func (r WebhookEndpointTestResult) RawJSON() string { return r.JSON.raw }
func (r *WebhookEndpointTestResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookEndpointWithSecret struct {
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
	// The HTTPS URL that receives webhook deliveries.
	URL string `json:"url" api:"required"`
	// The Unix timestamp of the last endpoint configuration or signing-secret change.
	// Initialized at creation; tests and unchanged updates do not advance it.
	UpdatedAt int64 `json:"updated_at" format:"unixtime"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		CreatedAt         respjson.Field
		EventTypes        respjson.Field
		Name              respjson.Field
		Object            respjson.Field
		SigningSecret     respjson.Field
		SigningSecretHint respjson.Field
		URL               respjson.Field
		UpdatedAt         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WebhookEndpointWithSecret) RawJSON() string { return r.JSON.raw }
func (r *WebhookEndpointWithSecret) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookEventTypeList struct {
	// The webhook event types available to the authenticated project.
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
func (r WebhookEventTypeList) RawJSON() string { return r.JSON.raw }
func (r *WebhookEventTypeList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookNewParams struct {
	// The event types that trigger deliveries to this endpoint.
	//
	// Any of "health.alert.triggered", "health.alert.resolved", "batch.completed",
	// "batch.failed", "batch.expired", "batch.cancelled", "response.completed",
	// "response.failed", "response.cancelled", "response.incomplete",
	// "eval.run.succeeded", "eval.run.failed", "eval.run.canceled",
	// "fine_tuning.job.succeeded", "fine_tuning.job.failed",
	// "fine_tuning.job.cancelled", "realtime.call.incoming", "video.completed",
	// "video.failed", "agent.environment.ready", "agent.environment.failed",
	// "agent.environment.suspended", "agent.environment.expired",
	// "agent.fleet.finished", "agent.session.created",
	// "agent.session.action_required", "agent.session.async_action_requested",
	// "agent.session.in_progress", "agent.session.idle", "agent.session.failed",
	// "safety.alert.created".
	EventTypes []string `json:"event_types,omitzero" api:"required"`
	// A human-readable name for the webhook endpoint.
	Name string `json:"name" api:"required"`
	// The HTTPS URL that receives webhook deliveries.
	URL string `json:"url" api:"required"`
	paramObj
}

func (r WebhookNewParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *WebhookNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookUpdateParams struct {
	// A new human-readable name for the webhook endpoint.
	Name param.Opt[string] `json:"name,omitzero"`
	// A new HTTPS URL that receives webhook deliveries.
	URL param.Opt[string] `json:"url,omitzero"`
	// The complete set of event types that should trigger deliveries.
	//
	// Any of "health.alert.triggered", "health.alert.resolved", "batch.completed",
	// "batch.failed", "batch.expired", "batch.cancelled", "response.completed",
	// "response.failed", "response.cancelled", "response.incomplete",
	// "eval.run.succeeded", "eval.run.failed", "eval.run.canceled",
	// "fine_tuning.job.succeeded", "fine_tuning.job.failed",
	// "fine_tuning.job.cancelled", "realtime.call.incoming", "video.completed",
	// "video.failed", "agent.environment.ready", "agent.environment.failed",
	// "agent.environment.suspended", "agent.environment.expired",
	// "agent.fleet.finished", "agent.session.created",
	// "agent.session.action_required", "agent.session.async_action_requested",
	// "agent.session.in_progress", "agent.session.idle", "agent.session.failed",
	// "safety.alert.created".
	EventTypes []string `json:"event_types,omitzero"`
	paramObj
}

func (r WebhookUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *WebhookUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookListParams struct {
	// ID of the last webhook endpoint from the previous page.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Maximum number of webhook endpoints to return. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WebhookListParams]'s query parameters as `url.Values`.
func (r WebhookListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WebhookRotateSecretParams struct {
	// Whether to keep the previous signing secret valid for 24 hours after rotation.
	// Defaults to false, which invalidates the previous secret immediately.
	KeepOldSecretActiveFor24Hours param.Opt[bool] `json:"keep_old_secret_active_for_24_hours,omitzero"`
	paramObj
}

func (r WebhookRotateSecretParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookRotateSecretParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *WebhookRotateSecretParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WebhookTestParams struct {
	// The event type to send as a sample delivery.
	//
	// Any of "health.alert.triggered", "health.alert.resolved", "batch.completed",
	// "batch.failed", "batch.expired", "batch.cancelled", "response.completed",
	// "response.failed", "response.cancelled", "response.incomplete",
	// "eval.run.succeeded", "eval.run.failed", "eval.run.canceled",
	// "fine_tuning.job.succeeded", "fine_tuning.job.failed",
	// "fine_tuning.job.cancelled", "realtime.call.incoming", "video.completed",
	// "video.failed", "agent.environment.ready", "agent.environment.failed",
	// "agent.environment.suspended", "agent.environment.expired",
	// "agent.fleet.finished", "agent.session.created",
	// "agent.session.action_required", "agent.session.async_action_requested",
	// "agent.session.in_progress", "agent.session.idle", "agent.session.failed",
	// "safety.alert.created".
	EventType WebhookTestParamsEventType `json:"event_type,omitzero" api:"required"`
	paramObj
}

func (r WebhookTestParams) MarshalJSON() (data []byte, err error) {
	type shadow WebhookTestParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *WebhookTestParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The event type to send as a sample delivery.
type WebhookTestParamsEventType string

const (
	WebhookTestParamsEventTypeHealthAlertTriggered             WebhookTestParamsEventType = "health.alert.triggered"
	WebhookTestParamsEventTypeHealthAlertResolved              WebhookTestParamsEventType = "health.alert.resolved"
	WebhookTestParamsEventTypeBatchCompleted                   WebhookTestParamsEventType = "batch.completed"
	WebhookTestParamsEventTypeBatchFailed                      WebhookTestParamsEventType = "batch.failed"
	WebhookTestParamsEventTypeBatchExpired                     WebhookTestParamsEventType = "batch.expired"
	WebhookTestParamsEventTypeBatchCancelled                   WebhookTestParamsEventType = "batch.cancelled"
	WebhookTestParamsEventTypeResponseCompleted                WebhookTestParamsEventType = "response.completed"
	WebhookTestParamsEventTypeResponseFailed                   WebhookTestParamsEventType = "response.failed"
	WebhookTestParamsEventTypeResponseCancelled                WebhookTestParamsEventType = "response.cancelled"
	WebhookTestParamsEventTypeResponseIncomplete               WebhookTestParamsEventType = "response.incomplete"
	WebhookTestParamsEventTypeEvalRunSucceeded                 WebhookTestParamsEventType = "eval.run.succeeded"
	WebhookTestParamsEventTypeEvalRunFailed                    WebhookTestParamsEventType = "eval.run.failed"
	WebhookTestParamsEventTypeEvalRunCanceled                  WebhookTestParamsEventType = "eval.run.canceled"
	WebhookTestParamsEventTypeFineTuningJobSucceeded           WebhookTestParamsEventType = "fine_tuning.job.succeeded"
	WebhookTestParamsEventTypeFineTuningJobFailed              WebhookTestParamsEventType = "fine_tuning.job.failed"
	WebhookTestParamsEventTypeFineTuningJobCancelled           WebhookTestParamsEventType = "fine_tuning.job.cancelled"
	WebhookTestParamsEventTypeRealtimeCallIncoming             WebhookTestParamsEventType = "realtime.call.incoming"
	WebhookTestParamsEventTypeVideoCompleted                   WebhookTestParamsEventType = "video.completed"
	WebhookTestParamsEventTypeVideoFailed                      WebhookTestParamsEventType = "video.failed"
	WebhookTestParamsEventTypeAgentEnvironmentReady            WebhookTestParamsEventType = "agent.environment.ready"
	WebhookTestParamsEventTypeAgentEnvironmentFailed           WebhookTestParamsEventType = "agent.environment.failed"
	WebhookTestParamsEventTypeAgentEnvironmentSuspended        WebhookTestParamsEventType = "agent.environment.suspended"
	WebhookTestParamsEventTypeAgentEnvironmentExpired          WebhookTestParamsEventType = "agent.environment.expired"
	WebhookTestParamsEventTypeAgentFleetFinished               WebhookTestParamsEventType = "agent.fleet.finished"
	WebhookTestParamsEventTypeAgentSessionCreated              WebhookTestParamsEventType = "agent.session.created"
	WebhookTestParamsEventTypeAgentSessionActionRequired       WebhookTestParamsEventType = "agent.session.action_required"
	WebhookTestParamsEventTypeAgentSessionAsyncActionRequested WebhookTestParamsEventType = "agent.session.async_action_requested"
	WebhookTestParamsEventTypeAgentSessionInProgress           WebhookTestParamsEventType = "agent.session.in_progress"
	WebhookTestParamsEventTypeAgentSessionIdle                 WebhookTestParamsEventType = "agent.session.idle"
	WebhookTestParamsEventTypeAgentSessionFailed               WebhookTestParamsEventType = "agent.session.failed"
	WebhookTestParamsEventTypeSafetyAlertCreated               WebhookTestParamsEventType = "safety.alert.created"
)
