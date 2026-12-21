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
	"github.com/openai/openai-go/v4/packages/ssestream"
	"github.com/openai/openai-go/v4/shared/constant"
)

// BetaAgentSessionService contains methods and other services that help with
// interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaAgentSessionService] method instead.
type BetaAgentSessionService struct {
	Options            []option.RequestOption
	Subagents          BetaAgentSessionSubagentService
	Artifacts          BetaAgentSessionArtifactService
	Items              BetaAgentSessionItemService
	OutcomeEvaluations BetaAgentSessionOutcomeEvaluationService
	Events             BetaAgentSessionEventService
	Traces             BetaAgentSessionTraceService
	Turns              BetaAgentSessionTurnService
}

// NewBetaAgentSessionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewBetaAgentSessionService(opts ...option.RequestOption) (r BetaAgentSessionService) {
	r = BetaAgentSessionService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.Subagents = NewBetaAgentSessionSubagentService(opts...)
	r.Artifacts = NewBetaAgentSessionArtifactService(opts...)
	r.Items = NewBetaAgentSessionItemService(opts...)
	r.OutcomeEvaluations = NewBetaAgentSessionOutcomeEvaluationService(opts...)
	r.Events = NewBetaAgentSessionEventService(opts...)
	r.Traces = NewBetaAgentSessionTraceService(opts...)
	r.Turns = NewBetaAgentSessionTurnService(opts...)
	return
}

// Creates a managed agent session, optionally submits initial input, and returns
// the session or streams its events when stream is true. See
// [running sessions](https://developers.openai.com/api/docs/guides/agents-api/sessions).
func (r *BetaAgentSessionService) New(ctx context.Context, body BetaAgentSessionNewParams, opts ...option.RequestOption) (res *AgentSession, err error) {
	if len(body.ToolHandlers) != 0 {
		return nil, errors.New("ToolHandlers requires NewStreaming")
	}
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	path := "agents/sessions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Creates a managed agent session, optionally submits initial input, and returns
// the session or streams its events when stream is true. See
// [running sessions](https://developers.openai.com/api/docs/guides/agents-api/sessions).
func (r *BetaAgentSessionService) NewStreaming(ctx context.Context, body BetaAgentSessionNewParams, opts ...option.RequestOption) (stream *ssestream.Stream[AgentSessionEventUnion]) {
	toolOpts := opts
	var cancel context.CancelFunc
	if len(body.ToolHandlers) != 0 {
		ctx, cancel = context.WithCancel(ctx)
	}
	var (
		raw *http.Response
		err error
	)
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	if cancel != nil {
		capture, require := agentStreamResponseGuard[http.Response]()
		preClientOpts = append(preClientOpts, capture)
		opts = append(slices.Clone(opts), require)
	}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	opts = append(opts, option.WithJSONSet("stream", true))
	path := "agents/sessions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &raw, opts...)
	stream = ssestream.NewStreamWithBetaAccumulator[AgentSessionEventUnion](ssestream.NewDecoder(raw), err, &betaAgentTurnCollector{}).WithEventsMode()
	if cancel != nil {
		return betaAgentCreationStream(ctx, cancel, r, stream, body.ToolHandlers, toolOpts)
	}
	return stream
}

// Retrieves the current state of a managed agent session. See
// [managing sessions](https://developers.openai.com/api/docs/guides/agents-api/sessions/manage).
func (r *BetaAgentSessionService) Get(ctx context.Context, sessionID string, opts ...option.RequestOption) (res *AgentSession, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if sessionID == "" {
		err = errors.New("missing required session_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/sessions/%s", sessionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates session tools, vaults, metadata, model, reasoning effort, service tier,
// or the default prompt cache lifetime. Model settings apply to subsequent turns.
// Omitted fields are unchanged. See
// [managing sessions](https://developers.openai.com/api/docs/guides/agents-api/sessions/manage).
func (r *BetaAgentSessionService) Update(ctx context.Context, sessionID string, body BetaAgentSessionUpdateParams, opts ...option.RequestOption) (res *AgentSession, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if sessionID == "" {
		err = errors.New("missing required session_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/sessions/%s", sessionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Lists managed agent sessions using ID-based pagination and the requested sort
// order. See
// [managing sessions](https://developers.openai.com/api/docs/guides/agents-api/sessions/manage).
func (r *BetaAgentSessionService) List(ctx context.Context, query BetaAgentSessionListParams, opts ...option.RequestOption) (res *pagination.CursorPage[AgentSession], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1"), option.WithResponseInto(&raw)}, opts...)
	path := "agents/sessions"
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

// Lists managed agent sessions using ID-based pagination and the requested sort
// order. See
// [managing sessions](https://developers.openai.com/api/docs/guides/agents-api/sessions/manage).
func (r *BetaAgentSessionService) ListAutoPaging(ctx context.Context, query BetaAgentSessionListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[AgentSession] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, query, opts...))
}

// Removes a managed agent session from the public API and returns a deletion
// confirmation. If backend execution has ended, deletion can cancel a still-open
// public turn and abandon unpublished outputs. Deletion may stop an active turn.
// If an active turn prevents deletion, cancel it or wait for it to finish, then
// retry. Physical cleanup may continue asynchronously. See
// [managing sessions](https://developers.openai.com/api/docs/guides/agents-api/sessions/manage).
func (r *BetaAgentSessionService) Delete(ctx context.Context, sessionID string, opts ...option.RequestOption) (res *AgentSessionDeleted, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if sessionID == "" {
		err = errors.New("missing required session_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/sessions/%s", sessionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type BetaAgentSessionNewParams struct {
	// ToolHandlers runs local functions during NewStreaming iteration. This beta
	// helper option is never sent to the API. Use NewStreaming, not New, with handlers.
	ToolHandlers map[string]AgentToolHandler `json:"-"`

	// The ID of an agent saved in your project or published by OpenAI. Omit `agent` to
	// use its settings unchanged.
	AgentID param.Opt[string] `json:"agent_id,omitzero"`
	// Initial events may contain a set_outcome command, a message, or both in that
	// order. Supply a message in either input or events, never both.
	Events []AgentSessionInputParamUnion `json:"events,omitzero"`
	// Initial input to submit when the session is created. A string is shorthand for a
	// single user message. Required when `environment.type` is `none`, or when
	// `stream` is `true` for an environment that is not `self_hosted`; optional for
	// self-hosted and non-streaming execution environments.
	Input BetaAgentSessionNewParamsInputUnion `json:"input,omitzero"`
	// Up to 16 string key-value pairs, with keys up to 64 and values up to 512
	// characters. Omission or null defaults to an empty map.
	Metadata map[string]string `json:"metadata,omitzero"`
	// Default prompt cache lifetime for turns in this session. Omit to use the model
	// default.
	PromptCacheOptions BetaAgentSessionNewParamsPromptCacheOptions `json:"prompt_cache_options,omitzero"`
	// Optional spending limit in USD cents. Omission or null creates an unlimited
	// session.
	SpendControl BetaAgentSessionNewParamsSpendControl `json:"spend_control,omitzero"`
	// The IDs of vaults made available to the session.
	VaultIDs []string `json:"vault_ids,omitzero"`
	// Cyber access program for all turns in this session. Omit to use the model
	// default.
	AccessPrograms BetaAgentSessionNewParamsAccessPrograms `json:"access_programs,omitzero"`
	// Pass an inline agent with a model, overrides alongside `agent_id`, or an edited
	// agent returned by GET. Changes apply only to this session.
	Agent BetaAgentSessionNewParamsAgent `json:"agent,omitzero"`
	// An execution environment or template for this session. Omit to use the agent's
	// default environment. When overriding that default inline with the same type,
	// omitted or null fields keep their saved values. Each supplied value replaces the
	// whole field. Supply at most one of `environment` and
	// `agent.default_environment`.
	Environment EnvironmentParamUnion `json:"environment,omitzero"`
	// Inactivity timeout. Send null to disable expiration. If session expiration is
	// unavailable, omit this field. Even null is rejected.
	ExpiresAfter AgentSessionExpirationParam `json:"expires_after,omitzero"`
	// Action review mode. Omit to use none.
	//
	// Any of "none", "auto_review".
	Review BetaAgentSessionNewParamsReview `json:"review,omitzero"`
	// Options for the event stream. Only allowed when `stream` is `true`.
	StreamOptions BetaAgentSessionNewParamsStreamOptions `json:"stream_options,omitzero"`
	paramObj
}

func (r BetaAgentSessionNewParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cyber access program for all turns in this session. Omit to use the model
// default.
type BetaAgentSessionNewParamsAccessPrograms struct {
	// Selects a cyber access program compatible with the model. Daybreak requires
	// access to the selected tier. Omit to use the model default.
	//
	// Any of "standard", "daybreak_blue", "daybreak_red".
	Cyber string `json:"cyber,omitzero"`
	paramObj
}

func (r BetaAgentSessionNewParamsAccessPrograms) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsAccessPrograms
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsAccessPrograms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaAgentSessionNewParamsAccessPrograms](
		"cyber", "standard", "daybreak_blue", "daybreak_red",
	)
}

// Pass an inline agent with a model, overrides alongside `agent_id`, or an edited
// agent returned by GET. Changes apply only to this session.
type BetaAgentSessionNewParamsAgent struct {
	// Additional instructions appended to the agent's default base instructions. Omit
	// to leave unchanged.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// The model to use for the agent. The requested model name is preserved.
	Model param.Opt[string] `json:"model,omitzero"`
	// Context compaction settings.
	Compaction BetaAgentSessionNewParamsAgentCompaction `json:"compaction,omitzero"`
	// The service tier used for model requests.
	//
	// Any of "auto", "default", "flex", "priority", "fast", "ultrafast".
	ServiceTier string `json:"service_tier,omitzero"`
	// Tools available to the agent. Omit to inherit, or pass null to clear them. The
	// resolved tool list must fit within 8 MiB (8,388,608 bytes) of compact UTF-8
	// JSON.
	Tools []AgentToolParamUnion `json:"tools,omitzero"`
	// Experimental settings to merge by key. Omitted settings keep their current
	// values.
	Experimental BetaAgentSessionNewParamsAgentExperimental `json:"experimental,omitzero"`
	// Configuration for creating and coordinating subagents.
	MultiAgent MultiAgentConfigParam `json:"multi_agent,omitzero"`
	// Configuration for model reasoning. Omit to keep the current settings; pass
	// `null` to reset to the model's default effort.
	Reasoning AgentReasoningParam `json:"reasoning,omitzero"`
	// Configuration for text generated by the agent.
	Text AgentTextParam `json:"text,omitzero"`
	paramObj
}

func (r BetaAgentSessionNewParamsAgent) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsAgent
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaAgentSessionNewParamsAgent](
		"service_tier", "auto", "default", "flex", "priority", "fast", "ultrafast",
	)
}

// Context compaction settings.
type BetaAgentSessionNewParamsAgentCompaction struct {
	// Accepted for compatibility and ignored. Context compaction is always blocking.
	Async param.Opt[bool] `json:"async,omitzero"`
	paramObj
}

func (r BetaAgentSessionNewParamsAgentCompaction) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsAgentCompaction
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsAgentCompaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Experimental settings to merge by key. Omitted settings keep their current
// values.
type BetaAgentSessionNewParamsAgentExperimental struct {
	// Whether to give the model periodic current-time reminders. Omit to keep the
	// current setting.
	TimeAwareness param.Opt[bool] `json:"time_awareness,omitzero"`
	paramObj
}

func (r BetaAgentSessionNewParamsAgentExperimental) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsAgentExperimental
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsAgentExperimental) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaAgentSessionNewParamsInputUnion struct {
	OfString               param.Opt[string]                  `json:",omitzero,inline"`
	OfArrayOfInputMessages []AgentSessionInputMessageParam    `json:",omitzero,inline"`
	OfArrayOfCreateItems   []AgentSessionCreateItemUnionParam `json:",omitzero,inline"`
	paramUnion
}

func (u BetaAgentSessionNewParamsInputUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfArrayOfInputMessages, u.OfArrayOfCreateItems)
}
func (u *BetaAgentSessionNewParamsInputUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Default prompt cache lifetime for turns in this session. Omit to use the model
// default.
type BetaAgentSessionNewParamsPromptCacheOptions struct {
	// Minimum lifetime for new prompt cache entries. Defaults to 30 minutes.
	//
	// Any of "30m", "12h".
	Ttl string `json:"ttl,omitzero"`
	paramObj
}

func (r BetaAgentSessionNewParamsPromptCacheOptions) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsPromptCacheOptions
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsPromptCacheOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaAgentSessionNewParamsPromptCacheOptions](
		"ttl", "30m", "12h",
	)
}

// Action review mode. Omit to use none.
type BetaAgentSessionNewParamsReview string

const (
	BetaAgentSessionNewParamsReviewNone       BetaAgentSessionNewParamsReview = "none"
	BetaAgentSessionNewParamsReviewAutoReview BetaAgentSessionNewParamsReview = "auto_review"
)

// Optional spending limit in USD cents. Omission or null creates an unlimited
// session.
//
// The property Limit is required.
type BetaAgentSessionNewParamsSpendControl struct {
	// Positive USD cents, or null to remove the limit.
	Limit param.Opt[int64] `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r BetaAgentSessionNewParamsSpendControl) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsSpendControl
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsSpendControl) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Options for the event stream. Only allowed when `stream` is `true`.
type BetaAgentSessionNewParamsStreamOptions struct {
	// Whether to include obfuscation padding in events on this connection. Defaults to
	// `true`.
	IncludeObfuscation param.Opt[bool] `json:"include_obfuscation,omitzero"`
	paramObj
}

func (r BetaAgentSessionNewParamsStreamOptions) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsStreamOptions
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsStreamOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentSessionUpdateParams struct {
	// Cyber program for subsequent turns. Send null to restore the model default.
	AccessPrograms BetaAgentSessionUpdateParamsAccessPrograms `json:"access_programs,omitzero"`
	// Replaces all metadata. Omit to leave unchanged, or pass null or {} to clear it.
	// Up to 16 string key-value pairs, with keys up to 64 and values up to 512
	// characters.
	Metadata map[string]string `json:"metadata,omitzero"`
	// Default prompt cache lifetime for future turns. Send null to clear the session
	// default.
	PromptCacheOptions BetaAgentSessionUpdateParamsPromptCacheOptions `json:"prompt_cache_options,omitzero"`
	// Omit to retain the limit; null or a null limit removes it without resetting
	// spend.
	SpendControl BetaAgentSessionUpdateParamsSpendControl `json:"spend_control,omitzero"`
	// Replaces the session's referenced vaults. Omit to retain them; null or [] clears
	// them.
	VaultIDs []string `json:"vault_ids,omitzero"`
	// Agent settings to update on this session. Omitted fields stay unchanged.
	Agent BetaAgentSessionUpdateParamsAgent `json:"agent,omitzero"`
	// Inactivity timeout. Send null to disable expiration. If session expiration is
	// unavailable, omit this field. Even null is rejected.
	ExpiresAfter AgentSessionExpirationParam `json:"expires_after,omitzero"`
	// Default action review for new root turns. Existing turns and their subagents
	// keep their review mode.
	//
	// Any of "none", "auto_review".
	Review BetaAgentSessionUpdateParamsReview `json:"review,omitzero"`
	paramObj
}

func (r BetaAgentSessionUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionUpdateParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cyber program for subsequent turns. Send null to restore the model default.
type BetaAgentSessionUpdateParamsAccessPrograms struct {
	// Cyber access program for subsequent turns. Omit to keep the current selection or
	// send null to restore the model default.
	//
	// Any of "standard", "daybreak_blue", "daybreak_red".
	Cyber param.Opt[string] `json:"cyber,omitzero"`
	paramObj
}

func (r BetaAgentSessionUpdateParamsAccessPrograms) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionUpdateParamsAccessPrograms
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionUpdateParamsAccessPrograms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Agent settings to update on this session. Omitted fields stay unchanged.
type BetaAgentSessionUpdateParamsAgent struct {
	// The model for subsequent turns. Omit to keep the current model.
	Model param.Opt[string] `json:"model,omitzero"`
	// Omit to keep the current tier. Null resets it to auto.
	//
	// Any of "auto", "default", "flex", "priority", "fast", "ultrafast".
	ServiceTier param.Opt[string] `json:"service_tier,omitzero"`
	// Replaces the session tools. Functions and MCP servers change on the next model
	// call. Built-in tools change by the next turn. Omit to keep the current tools, or
	// pass null or an empty array to clear them.
	Tools *[]AgentToolParamUnion `json:"tools,omitzero"`
	// Reasoning settings to update. Omit to keep the current effort.
	Reasoning BetaAgentSessionUpdateParamsAgentReasoning `json:"reasoning,omitzero"`
	paramObj
}

func (r BetaAgentSessionUpdateParamsAgent) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionUpdateParamsAgent
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionUpdateParamsAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Reasoning settings to update. Omit to keep the current effort.
type BetaAgentSessionUpdateParamsAgentReasoning struct {
	// Omit to keep the current effort. Null selects the model's default effort.
	//
	// Any of "none", "minimal", "low", "medium", "high", "xhigh", "max", "persistent".
	Effort param.Opt[string] `json:"effort,omitzero"`
	paramObj
}

func (r BetaAgentSessionUpdateParamsAgentReasoning) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionUpdateParamsAgentReasoning
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionUpdateParamsAgentReasoning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Default prompt cache lifetime for future turns. Send null to clear the session
// default.
type BetaAgentSessionUpdateParamsPromptCacheOptions struct {
	// Minimum lifetime for new prompt cache entries. Defaults to 30 minutes.
	//
	// Any of "30m", "12h".
	Ttl string `json:"ttl,omitzero"`
	paramObj
}

func (r BetaAgentSessionUpdateParamsPromptCacheOptions) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionUpdateParamsPromptCacheOptions
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionUpdateParamsPromptCacheOptions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaAgentSessionUpdateParamsPromptCacheOptions](
		"ttl", "30m", "12h",
	)
}

// Default action review for new root turns. Existing turns and their subagents
// keep their review mode.
type BetaAgentSessionUpdateParamsReview string

const (
	BetaAgentSessionUpdateParamsReviewNone       BetaAgentSessionUpdateParamsReview = "none"
	BetaAgentSessionUpdateParamsReviewAutoReview BetaAgentSessionUpdateParamsReview = "auto_review"
)

// Omit to retain the limit; null or a null limit removes it without resetting
// spend.
//
// The property Limit is required.
type BetaAgentSessionUpdateParamsSpendControl struct {
	// Positive USD cents, or null to remove the limit.
	Limit param.Opt[int64] `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r BetaAgentSessionUpdateParamsSpendControl) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionUpdateParamsSpendControl
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionUpdateParamsSpendControl) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaAgentSessionListParams struct {
	// Return resources after this resource ID in the selected order.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Only return sessions whose root agent has this ID. Omit to return sessions for
	// all agents.
	AgentID param.Opt[string] `query:"agent_id,omitzero" json:"-"`
	// The maximum number of resources to return, between 1 and 100. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Exact string matches supplied as `metadata[key]=value`. All supplied pairs must
	// match. Up to 16 pairs, with keys from 1 to 64 characters and values up to 512
	// characters. New sessions and metadata updates may take time to appear in
	// filtered results.
	Metadata *map[string]string `query:"metadata,omitzero" json:"-"`
	// The order in which resources are returned. Defaults to `desc`.
	//
	// Any of "asc", "desc".
	Order BetaAgentSessionListParamsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaAgentSessionListParams]'s query parameters as
// `url.Values`.
func (r BetaAgentSessionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The order in which resources are returned. Defaults to `desc`.
type BetaAgentSessionListParamsOrder string

const (
	BetaAgentSessionListParamsOrderAsc  BetaAgentSessionListParamsOrder = "asc"
	BetaAgentSessionListParamsOrderDesc BetaAgentSessionListParamsOrder = "desc"
)

// A user message with text or structured content.
//
// The properties Content, Role are required.
type BetaAgentSessionNewParamsInputSessionMessageParamUser struct {
	// The content of the message.
	Content BetaAgentSessionNewParamsInputSessionMessageParamUserContentUnion `json:"content,omitzero" api:"required"`
	// The type of a message item.
	//
	// Any of "message".
	Type string `json:"type,omitzero"`
	// The type of the object. Always `user`.
	//
	// This field can be elided, and will marshal its zero value as "user".
	Role constant.User `json:"role" default:"user"`
	paramObj
}

func (r BetaAgentSessionNewParamsInputSessionMessageParamUser) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsInputSessionMessageParamUser
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsInputSessionMessageParamUser) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaAgentSessionNewParamsInputSessionMessageParamUser](
		"type", "message",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaAgentSessionNewParamsInputSessionMessageParamUserContentUnion struct {
	OfString               param.Opt[string]        `json:",omitzero,inline"`
	OfArrayOfContentInputs []InputContentParamUnion `json:",omitzero,inline"`
	paramUnion
}

func (u BetaAgentSessionNewParamsInputSessionMessageParamUserContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfArrayOfContentInputs)
}
func (u *BetaAgentSessionNewParamsInputSessionMessageParamUserContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Content, Role are required.
type BetaAgentSessionNewParamsInputSessionMessageParamDeveloper struct {
	Content BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentUnion `json:"content,omitzero" api:"required"`
	// The type of a message item.
	//
	// Any of "message".
	Type string `json:"type,omitzero"`
	// The type of the object. Always `developer`.
	//
	// This field can be elided, and will marshal its zero value as "developer".
	Role constant.Developer `json:"role" default:"developer"`
	paramObj
}

func (r BetaAgentSessionNewParamsInputSessionMessageParamDeveloper) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsInputSessionMessageParamDeveloper
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsInputSessionMessageParamDeveloper) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaAgentSessionNewParamsInputSessionMessageParamDeveloper](
		"type", "message",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentUnion struct {
	OfString                                                         param.Opt[string]                                                       `json:",omitzero,inline"`
	OfArrayOfAgentSessionNewParamsInputSessionMessageParamDevelopers []BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentItem `json:",omitzero,inline"`
	paramUnion
}

func (u BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfArrayOfAgentSessionNewParamsInputSessionMessageParamDevelopers)
}
func (u *BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Text, Type are required.
type BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentItem struct {
	Text string `json:"text" api:"required"`
	// The type of the object. Always `input_text`.
	//
	// This field can be elided, and will marshal its zero value as "input_text".
	Type constant.InputText `json:"type" default:"input_text"`
	paramObj
}

func (r BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentItem) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentItem
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsInputSessionMessageParamDeveloperContentItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Content, Role are required.
type BetaAgentSessionNewParamsInputSessionMessageParamAssistant struct {
	Content BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentUnion `json:"content,omitzero" api:"required"`
	// The phase of an assistant message.
	//
	// Any of "commentary", "final_answer".
	Phase string `json:"phase,omitzero"`
	// The type of a message item.
	//
	// Any of "message".
	Type string `json:"type,omitzero"`
	// The type of the object. Always `assistant`.
	//
	// This field can be elided, and will marshal its zero value as "assistant".
	Role constant.Assistant `json:"role" default:"assistant"`
	paramObj
}

func (r BetaAgentSessionNewParamsInputSessionMessageParamAssistant) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsInputSessionMessageParamAssistant
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsInputSessionMessageParamAssistant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaAgentSessionNewParamsInputSessionMessageParamAssistant](
		"phase", "commentary", "final_answer",
	)
	apijson.RegisterFieldValidator[BetaAgentSessionNewParamsInputSessionMessageParamAssistant](
		"type", "message",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentUnion struct {
	OfString                                                         param.Opt[string]                                                       `json:",omitzero,inline"`
	OfArrayOfAgentSessionNewParamsInputSessionMessageParamAssistants []BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentItem `json:",omitzero,inline"`
	// Check if union is this variant with
	// !param.IsOmitted(union.OfArrayOfAgentSessionNewParamsInputSessionMessageParamAssistants2)
	OfArrayOfAgentSessionNewParamsInputSessionMessageParamAssistants2 []BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentItem `json:",omitzero,inline"`
	paramUnion
}

func (u BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfArrayOfAgentSessionNewParamsInputSessionMessageParamAssistants, u.OfArrayOfAgentSessionNewParamsInputSessionMessageParamAssistants2)
}
func (u *BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties Text, Type are required.
type BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentItem struct {
	Text string `json:"text" api:"required"`
	// The type of the object. Always `input_text`.
	//
	// This field can be elided, and will marshal its zero value as "input_text".
	Type constant.InputText `json:"type" default:"input_text"`
	paramObj
}

func (r BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentItem) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentItem
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsInputSessionMessageParamAssistantContentItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A historical call. If a result is supplied, it must follow the call and use its
// ID.
//
// The properties Arguments, CallID, Name, Type are required.
type BetaAgentSessionNewParamsInputFunctionCall struct {
	Arguments string `json:"arguments" api:"required"`
	CallID    string `json:"call_id" api:"required"`
	Name      string `json:"name" api:"required"`
	// The type of the object. Always `function_call`.
	//
	// This field can be elided, and will marshal its zero value as "function_call".
	Type constant.FunctionCall `json:"type" default:"function_call"`
	paramObj
}

func (r BetaAgentSessionNewParamsInputFunctionCall) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsInputFunctionCall
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsInputFunctionCall) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties CallID, Output, Type are required.
type BetaAgentSessionNewParamsInputFunctionCallOutput struct {
	CallID string `json:"call_id" api:"required"`
	Output string `json:"output" api:"required"`
	// The type of the object. Always `function_call_output`.
	//
	// This field can be elided, and will marshal its zero value as
	// "function_call_output".
	Type constant.FunctionCallOutput `json:"type" default:"function_call_output"`
	paramObj
}

func (r BetaAgentSessionNewParamsInputFunctionCallOutput) MarshalJSON() (data []byte, err error) {
	type shadow BetaAgentSessionNewParamsInputFunctionCallOutput
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaAgentSessionNewParamsInputFunctionCallOutput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
