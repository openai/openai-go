// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
	"github.com/openai/openai-go/v4/shared/constant"
	"github.com/tidwall/gjson"
)

// Create and manage model responses.
//
// BetaResponseInputTokenService contains methods and other services that help with
// interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaResponseInputTokenService] method instead.
type BetaResponseInputTokenService struct {
	Options []option.RequestOption
}

// NewBetaResponseInputTokenService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewBetaResponseInputTokenService(opts ...option.RequestOption) (r BetaResponseInputTokenService) {
	r = BetaResponseInputTokenService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Returns input token counts of the request.
//
// Returns an object with `object` set to `response.input_tokens` and an
// `input_tokens` count.
func (r *BetaResponseInputTokenService) Count(ctx context.Context, params BetaResponseInputTokenCountParams, opts ...option.RequestOption) (res *BetaResponseInputTokenCountResponse, err error) {
	var headerOpts []option.RequestOption
	for _, v := range params.Betas {
		headerOpts = append(headerOpts, option.WithHeaderAdd("openai-beta", fmt.Sprintf("%v", v)))
	}
	opts = slices.Concat(headerOpts, opts)
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "responses/input_tokens?beta=true"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type BetaResponseInputTokenCountResponse struct {
	InputTokens int64                        `json:"input_tokens" api:"required"`
	Object      constant.ResponseInputTokens `json:"object" default:"response.input_tokens"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputTokens respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaResponseInputTokenCountResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaResponseInputTokenCountResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BetaResponseInputTokenCountParams struct {
	// A system (or developer) message inserted into the model's context. When used
	// along with `previous_response_id`, the instructions from a previous response
	// will not be carried over to the next response. This makes it simple to swap out
	// system (or developer) messages in new responses.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// Use the same model ID as in your Responses request. OpenAI offers a wide range
	// of models with different capabilities, performance characteristics, and price
	// points. Refer to the
	// [model guide](https://developers.openai.com/api/docs/models) to browse and
	// compare available models.
	Model param.Opt[string] `json:"model,omitzero"`
	// Whether to allow the model to run tool calls in parallel.
	ParallelToolCalls param.Opt[bool] `json:"parallel_tool_calls,omitzero"`
	// The unique ID of the previous response to the model. Use this to create
	// multi-turn conversations. Learn more about
	// [conversation state](https://developers.openai.com/api/docs/guides/conversation-state).
	// Cannot be used in conjunction with `conversation`.
	PreviousResponseID param.Opt[string] `json:"previous_response_id,omitzero"`
	// The conversation that this response belongs to. Items from this conversation are
	// prepended to `input_items` for this response request. Input items and output
	// items from this response are automatically added to this conversation after this
	// response completes.
	Conversation BetaResponseInputTokenCountParamsConversationUnion `json:"conversation,omitzero"`
	// The input items to count.
	Input BetaResponseInputTokenCountParamsInputUnion `json:"input,omitzero"`
	// Configuration options for
	// [reasoning models](https://developers.openai.com/api/docs/guides/reasoning).
	Reasoning BetaResponseInputTokenCountParamsReasoning `json:"reasoning,omitzero"`
	// Configuration options for a text response from the model. Can be plain text or
	// structured JSON data. Learn more:
	//
	//   - [Text inputs and outputs](https://developers.openai.com/api/docs/guides/text)
	//   - [Structured Outputs](https://developers.openai.com/api/docs/guides/structured-outputs)
	Text BetaResponseInputTokenCountParamsText `json:"text,omitzero"`
	// Controls which tool the model should use, if any.
	ToolChoice BetaResponseInputTokenCountParamsToolChoiceUnion `json:"tool_choice,omitzero"`
	// An array of tools the model may call while generating a response. You can
	// specify which tool to use by setting the `tool_choice` parameter.
	Tools []BetaToolUnionParam `json:"tools,omitzero"`
	// Access-program settings to use when counting input tokens.
	AccessPrograms BetaResponseInputTokenCountParamsAccessPrograms `json:"access_programs,omitzero"`
	// A model-owned style preset to apply to this request. Omit this parameter to use
	// the model's default style. Supported values may expand over time. Values must be
	// at most 64 characters.
	Personality BetaResponseInputTokenCountParamsPersonality `json:"personality,omitzero"`
	// The truncation strategy to use for the model response.
	//
	//   - `auto`: If the input to this Response exceeds the model's context window size,
	//     the model will truncate the response to fit the context window by dropping
	//     items from the beginning of the conversation. On some models, trimming can
	//     begin earlier because the API subtracts the model's maximum output allowance
	//     from its input limit before counting tokens.
	//   - `disabled` (default): If the input size will exceed the context window size
	//     for a model, the request will fail with a 400 error.
	//
	// Any of "auto", "disabled".
	Truncation BetaResponseInputTokenCountParamsTruncation `json:"truncation,omitzero"`
	// Any of "responses_multi_agent=v1".
	Betas []string `header:"openai-beta,omitzero" json:"-"`
	paramObj
}

func (r BetaResponseInputTokenCountParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaResponseInputTokenCountParams
	// ToParam may preserve a raw JSON override instead of populating the
	// typed fields. Check the tags on the actual request in either case.
	data, err = param.MarshalObject(r.paramObj, (*shadow)(&r))
	if err != nil {
		return nil, err
	}
	for _, kind := range gjson.GetBytes(data, "input.#.type").Array() {
		switch kind.Str {
		case "video_metadata_call", "video_metadata_call_output", "video_read_call", "video_read_call_output":
			return nil, fmt.Errorf("BetaResponseInputTokenCountParams: %s is not supported here", kind.Str)
		}
	}
	if gjson.GetBytes(data, `input.#(content.#(type=="input_video_reference")).content.#`).Exists() {
		return nil, fmt.Errorf("BetaResponseInputTokenCountParams: input_video_reference is not supported here")
	}
	for _, kind := range gjson.GetBytes(data, "tools.#.type").Array() {
		if kind.Str == "video_read" {
			return nil, fmt.Errorf("BetaResponseInputTokenCountParams.Tools: video_read is not supported here")
		}
	}
	return data, nil
}
func (r *BetaResponseInputTokenCountParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Access-program settings to use when counting input tokens.
type BetaResponseInputTokenCountParamsAccessPrograms struct {
	// The Cyber mode to use when counting input tokens. Use the same mode as your
	// generation request. Supported values are `standard`, `daybreak_blue`, and
	// `daybreak_red`. If omitted, counting uses Standard and does not automatically
	// select a Daybreak mode from the model or workspace access. Selecting a mode for
	// counting does not authorize generation or grant access to that mode. A
	// generation request independently applies its model and access requirements.
	//
	// Any of "standard", "daybreak_blue", "daybreak_red".
	Cyber string `json:"cyber,omitzero"`
	paramObj
}

func (r BetaResponseInputTokenCountParamsAccessPrograms) MarshalJSON() (data []byte, err error) {
	type shadow BetaResponseInputTokenCountParamsAccessPrograms
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaResponseInputTokenCountParamsAccessPrograms) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaResponseInputTokenCountParamsAccessPrograms](
		"cyber", "standard", "daybreak_blue", "daybreak_red",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaResponseInputTokenCountParamsConversationUnion struct {
	OfString             param.Opt[string]              `json:",omitzero,inline"`
	OfConversationObject *BetaResponseConversationParam `json:",omitzero,inline"`
	paramUnion
}

func (u BetaResponseInputTokenCountParamsConversationUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfConversationObject)
}
func (u *BetaResponseInputTokenCountParamsConversationUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaResponseInputTokenCountParamsInputUnion struct {
	OfString                     param.Opt[string]                 `json:",omitzero,inline"`
	OfBetaResponseInputItemArray []BetaResponseInputItemUnionParam `json:",omitzero,inline"`
	paramUnion
}

func (u BetaResponseInputTokenCountParamsInputUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfBetaResponseInputItemArray)
}
func (u *BetaResponseInputTokenCountParamsInputUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// A model-owned style preset to apply to this request. Omit this parameter to use
// the model's default style. Supported values may expand over time. Values must be
// at most 64 characters.
type BetaResponseInputTokenCountParamsPersonality string

const (
	BetaResponseInputTokenCountParamsPersonalityFriendly  BetaResponseInputTokenCountParamsPersonality = "friendly"
	BetaResponseInputTokenCountParamsPersonalityPragmatic BetaResponseInputTokenCountParamsPersonality = "pragmatic"
)

// Configuration options for
// [reasoning models](https://developers.openai.com/api/docs/guides/reasoning).
type BetaResponseInputTokenCountParamsReasoning struct {
	// Controls which reasoning items are rendered back to the model on later turns. If
	// omitted or set to `auto`, the model determines the context mode. The `gpt-5.6`
	// model family defaults to `all_turns`; earlier models default to `current_turn`.
	//
	// When returned on a response, this is the effective reasoning context mode used
	// for the response.
	//
	// Any of "auto", "current_turn", "all_turns".
	Context string `json:"context,omitzero"`
	// Controls how much the model reasons. Lower effort can reduce latency and
	// reasoning token use. Supported values and defaults depend on the model and API.
	// Values can include `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, and
	// `max`.
	//
	// The schema lists `medium` as the default. If you omit this field, the model's
	// default can be `none`. If you need `medium`, set it explicitly when supported. A
	// client that inserts `medium` can enable reasoning and cause the API to reject a
	// custom `temperature` or `top_p`.
	//
	// When creating a response, use `reasoning.effort`. In Chat Completions, use
	// `reasoning_effort`. The same model can accept `max` on Responses and reject it
	// on Chat Completions. Chat Completions can reject an explicit `null`. See the
	// [reasoning effort examples](https://developers.openai.com/api/docs/guides/reasoning#reasoning-effort).
	//
	// Any of "none", "minimal", "low", "medium", "high", "xhigh", "max".
	Effort string `json:"effort,omitzero"`
	// **Deprecated:** use `summary` instead.
	//
	// A summary of the reasoning performed by the model. This can be useful for
	// debugging and understanding the model's reasoning process. One of `auto`,
	// `concise`, or `detailed`.
	//
	// Any of "auto", "concise", "detailed".
	//
	// Deprecated: deprecated
	GenerateSummary string `json:"generate_summary,omitzero"`
	// A summary of the reasoning performed by the model. This can be useful for
	// debugging and understanding the model's reasoning process. One of `auto`,
	// `concise`, or `detailed`.
	//
	// Summary formats vary by model. Use `auto` to select the most detailed supported
	// summary.
	//
	// Any of "auto", "concise", "detailed".
	Summary string `json:"summary,omitzero"`
	// Experimental reasoning capabilities.
	Experimental BetaResponseInputTokenCountParamsReasoningExperimental `json:"experimental,omitzero"`
	// Controls the reasoning execution mode for the request. Some models support only
	// `standard`. With those models, omit `reasoning.mode` to use the default. See
	// [reasoning modes](https://developers.openai.com/api/docs/guides/reasoning#reasoning-mode).
	//
	// When returned on a response, this is the effective execution mode.
	Mode string `json:"mode,omitzero"`
	paramObj
}

func (r BetaResponseInputTokenCountParamsReasoning) MarshalJSON() (data []byte, err error) {
	type shadow BetaResponseInputTokenCountParamsReasoning
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaResponseInputTokenCountParamsReasoning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaResponseInputTokenCountParamsReasoning](
		"context", "auto", "current_turn", "all_turns",
	)
	apijson.RegisterFieldValidator[BetaResponseInputTokenCountParamsReasoning](
		"effort", "none", "minimal", "low", "medium", "high", "xhigh", "max",
	)
	apijson.RegisterFieldValidator[BetaResponseInputTokenCountParamsReasoning](
		"generate_summary", "auto", "concise", "detailed",
	)
	apijson.RegisterFieldValidator[BetaResponseInputTokenCountParamsReasoning](
		"summary", "auto", "concise", "detailed",
	)
}

// Experimental reasoning capabilities.
type BetaResponseInputTokenCountParamsReasoningExperimental struct {
	// To enable persistent reasoning, set `deadline` to `"24h"`, enable the `clock`
	// tool, and omit `reasoning.effort` or set it to null. Tool results and mid-turn
	// instructions keep the existing deadline. A new user turn after a final answer
	// starts another 24 hours.
	Persistent BetaResponseInputTokenCountParamsReasoningExperimentalPersistent `json:"persistent,omitzero"`
	paramObj
}

func (r BetaResponseInputTokenCountParamsReasoningExperimental) MarshalJSON() (data []byte, err error) {
	type shadow BetaResponseInputTokenCountParamsReasoningExperimental
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaResponseInputTokenCountParamsReasoningExperimental) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// To enable persistent reasoning, set `deadline` to `"24h"`, enable the `clock`
// tool, and omit `reasoning.effort` or set it to null. Tool results and mid-turn
// instructions keep the existing deadline. A new user turn after a final answer
// starts another 24 hours.
//
// The property Deadline is required.
type BetaResponseInputTokenCountParamsReasoningExperimentalPersistent struct {
	// Allow up to 24 hours for the turn, including time spent waiting for tools. The
	// `reasoning_deadline` item records the exact UTC cutoff.
	//
	// Any of "24h".
	Deadline string `json:"deadline,omitzero" api:"required"`
	paramObj
}

func (r BetaResponseInputTokenCountParamsReasoningExperimentalPersistent) MarshalJSON() (data []byte, err error) {
	type shadow BetaResponseInputTokenCountParamsReasoningExperimentalPersistent
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaResponseInputTokenCountParamsReasoningExperimentalPersistent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaResponseInputTokenCountParamsReasoningExperimentalPersistent](
		"deadline", "24h",
	)
}

type BetaResponseInputTokenCountParamsReasoningMode string

const (
	BetaResponseInputTokenCountParamsReasoningModeStandard BetaResponseInputTokenCountParamsReasoningMode = "standard"
	BetaResponseInputTokenCountParamsReasoningModePro      BetaResponseInputTokenCountParamsReasoningMode = "pro"
)

// Configuration options for a text response from the model. Can be plain text or
// structured JSON data. Learn more:
//
//   - [Text inputs and outputs](https://developers.openai.com/api/docs/guides/text)
//   - [Structured Outputs](https://developers.openai.com/api/docs/guides/structured-outputs)
type BetaResponseInputTokenCountParamsText struct {
	// Constrains the verbosity of the model's response. Lower values will result in
	// more concise responses, while higher values will result in more verbose
	// responses. Currently supported values are `low`, `medium`, and `high`. The
	// default is `medium`.
	//
	// Any of "low", "medium", "high".
	Verbosity string `json:"verbosity,omitzero"`
	// An object specifying the format that the model must output.
	//
	// Configuring `{ "type": "json_schema" }` enables Structured Outputs, which
	// ensures the model will match your supplied JSON schema. Learn more in the
	// [Structured Outputs guide](https://developers.openai.com/api/docs/guides/structured-outputs).
	//
	// The default format is `{ "type": "text" }` with no additional options.
	//
	// Setting to `{ "type": "json_object" }` enables the older JSON mode, which
	// ensures the message the model generates is valid JSON. Using `json_schema` is
	// preferred for models that support it.
	Format BetaResponseFormatTextConfigUnionParam `json:"format,omitzero"`
	paramObj
}

func (r BetaResponseInputTokenCountParamsText) MarshalJSON() (data []byte, err error) {
	type shadow BetaResponseInputTokenCountParamsText
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaResponseInputTokenCountParamsText) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[BetaResponseInputTokenCountParamsText](
		"verbosity", "low", "medium", "high",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BetaResponseInputTokenCountParamsToolChoiceUnion struct {
	// Check if union is this variant with !param.IsOmitted(union.OfToolChoiceMode)
	OfToolChoiceMode                                                                 param.Opt[BetaToolChoiceOptions]                                                     `json:",omitzero,inline"`
	OfAllowedTools                                                                   *BetaToolChoiceAllowedParam                                                          `json:",omitzero,inline"`
	OfHostedTool                                                                     *BetaToolChoiceTypesParam                                                            `json:",omitzero,inline"`
	OfFunctionTool                                                                   *BetaToolChoiceFunctionParam                                                         `json:",omitzero,inline"`
	OfMcpTool                                                                        *BetaToolChoiceMcpParam                                                              `json:",omitzero,inline"`
	OfCustomTool                                                                     *BetaToolChoiceCustomParam                                                           `json:",omitzero,inline"`
	OfBetaResponseInputTokenCountsToolChoiceBetaSpecificProgrammaticToolCallingParam *BetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam `json:",omitzero,inline"`
	OfSpecificApplyPatchToolChoice                                                   *BetaToolChoiceApplyPatchParam                                                       `json:",omitzero,inline"`
	OfSpecificShellToolChoice                                                        *BetaToolChoiceShellParam                                                            `json:",omitzero,inline"`
	paramUnion
}

func (u BetaResponseInputTokenCountParamsToolChoiceUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfToolChoiceMode,
		u.OfAllowedTools,
		u.OfHostedTool,
		u.OfFunctionTool,
		u.OfMcpTool,
		u.OfCustomTool,
		u.OfBetaResponseInputTokenCountsToolChoiceBetaSpecificProgrammaticToolCallingParam,
		u.OfSpecificApplyPatchToolChoice,
		u.OfSpecificShellToolChoice)
}
func (u *BetaResponseInputTokenCountParamsToolChoiceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaResponseInputTokenCountParamsToolChoiceUnion) GetMode() *string {
	if vt := u.OfAllowedTools; vt != nil {
		return (*string)(&vt.Mode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaResponseInputTokenCountParamsToolChoiceUnion) GetTools() []map[string]any {
	if vt := u.OfAllowedTools; vt != nil {
		return vt.Tools
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaResponseInputTokenCountParamsToolChoiceUnion) GetServerLabel() *string {
	if vt := u.OfMcpTool; vt != nil {
		return &vt.ServerLabel
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaResponseInputTokenCountParamsToolChoiceUnion) GetType() *string {
	if vt := u.OfAllowedTools; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfHostedTool; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfFunctionTool; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMcpTool; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfCustomTool; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfBetaResponseInputTokenCountsToolChoiceBetaSpecificProgrammaticToolCallingParam; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSpecificApplyPatchToolChoice; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfSpecificShellToolChoice; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaResponseInputTokenCountParamsToolChoiceUnion) GetName() *string {
	if vt := u.OfFunctionTool; vt != nil {
		return (*string)(&vt.Name)
	} else if vt := u.OfMcpTool; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfCustomTool; vt != nil {
		return (*string)(&vt.Name)
	}
	return nil
}

func NewBetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam() BetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam {
	return BetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam{
		Type: "programmatic_tool_calling",
	}
}

// This struct has a constant value, construct it with
// [NewBetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam].
type BetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam struct {
	// The tool to call. Always `programmatic_tool_calling`.
	Type constant.ProgrammaticToolCalling `json:"type" default:"programmatic_tool_calling"`
	paramObj
}

func (r BetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam) MarshalJSON() (data []byte, err error) {
	type shadow BetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *BetaResponseInputTokenCountParamsToolChoiceBetaSpecificProgrammaticToolCallingParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The truncation strategy to use for the model response.
//
//   - `auto`: If the input to this Response exceeds the model's context window size,
//     the model will truncate the response to fit the context window by dropping
//     items from the beginning of the conversation. On some models, trimming can
//     begin earlier because the API subtracts the model's maximum output allowance
//     from its input limit before counting tokens.
//   - `disabled` (default): If the input size will exceed the context window size
//     for a model, the request will fail with a 400 error.
type BetaResponseInputTokenCountParamsTruncation string

const (
	BetaResponseInputTokenCountParamsTruncationAuto     BetaResponseInputTokenCountParamsTruncation = "auto"
	BetaResponseInputTokenCountParamsTruncationDisabled BetaResponseInputTokenCountParamsTruncation = "disabled"
)
