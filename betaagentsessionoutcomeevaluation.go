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
)

// BetaAgentSessionOutcomeEvaluationService contains methods and other services
// that help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaAgentSessionOutcomeEvaluationService] method instead.
type BetaAgentSessionOutcomeEvaluationService struct {
	Options []option.RequestOption
}

// NewBetaAgentSessionOutcomeEvaluationService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewBetaAgentSessionOutcomeEvaluationService(opts ...option.RequestOption) (r BetaAgentSessionOutcomeEvaluationService) {
	r = BetaAgentSessionOutcomeEvaluationService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Returns one evaluation and its latest status.
func (r *BetaAgentSessionOutcomeEvaluationService) Get(ctx context.Context, sessionID string, outcomeID string, evaluationID string, opts ...option.RequestOption) (res *OutcomeEvaluation, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1")}, opts...)
	if sessionID == "" {
		err = errors.New("missing required session_id parameter")
		return nil, err
	}
	if outcomeID == "" {
		err = errors.New("missing required outcome_id parameter")
		return nil, err
	}
	if evaluationID == "" {
		err = errors.New("missing required evaluation_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/sessions/%s/outcomes/%s/evaluations/%s", sessionID, outcomeID, evaluationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Lists evaluations in turn order, including pending evaluations.
func (r *BetaAgentSessionOutcomeEvaluationService) List(ctx context.Context, sessionID string, outcomeID string, query BetaAgentSessionOutcomeEvaluationListParams, opts ...option.RequestOption) (res *pagination.CursorPage[OutcomeEvaluation], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("OpenAI-Beta", "agents=v1"), option.WithResponseInto(&raw)}, opts...)
	if sessionID == "" {
		err = errors.New("missing required session_id parameter")
		return nil, err
	}
	if outcomeID == "" {
		err = errors.New("missing required outcome_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("agents/sessions/%s/outcomes/%s/evaluations", sessionID, outcomeID)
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

// Lists evaluations in turn order, including pending evaluations.
func (r *BetaAgentSessionOutcomeEvaluationService) ListAutoPaging(ctx context.Context, sessionID string, outcomeID string, query BetaAgentSessionOutcomeEvaluationListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[OutcomeEvaluation] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, sessionID, outcomeID, query, opts...))
}

type OutcomeEvaluation struct {
	ID        string                 `json:"id" api:"required"`
	Error     OutcomeEvaluationError `json:"error" api:"required"`
	Feedback  string                 `json:"feedback" api:"required"`
	Iteration int64                  `json:"iteration" api:"required"`
	OutcomeID string                 `json:"outcome_id" api:"required"`
	SessionID string                 `json:"session_id" api:"required"`
	// Any of "queued", "in_progress", "completed", "interrupted", "failed".
	Status OutcomeEvaluationStatus `json:"status" api:"required"`
	TurnID string                  `json:"turn_id" api:"required"`
	// Tokens used by this evaluation alone, or null when unavailable.
	Usage TokenUsage `json:"usage" api:"required"`
	// Any of "pass", "needs_revision".
	Verdict OutcomeEvaluationVerdict `json:"verdict" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Error       respjson.Field
		Feedback    respjson.Field
		Iteration   respjson.Field
		OutcomeID   respjson.Field
		SessionID   respjson.Field
		Status      respjson.Field
		TurnID      respjson.Field
		Usage       respjson.Field
		Verdict     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutcomeEvaluation) RawJSON() string { return r.JSON.raw }
func (r *OutcomeEvaluation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OutcomeEvaluationError struct {
	Code    string `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OutcomeEvaluationError) RawJSON() string { return r.JSON.raw }
func (r *OutcomeEvaluationError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OutcomeEvaluationStatus string

const (
	OutcomeEvaluationStatusQueued      OutcomeEvaluationStatus = "queued"
	OutcomeEvaluationStatusInProgress  OutcomeEvaluationStatus = "in_progress"
	OutcomeEvaluationStatusCompleted   OutcomeEvaluationStatus = "completed"
	OutcomeEvaluationStatusInterrupted OutcomeEvaluationStatus = "interrupted"
	OutcomeEvaluationStatusFailed      OutcomeEvaluationStatus = "failed"
)

type OutcomeEvaluationVerdict string

const (
	OutcomeEvaluationVerdictPass          OutcomeEvaluationVerdict = "pass"
	OutcomeEvaluationVerdictNeedsRevision OutcomeEvaluationVerdict = "needs_revision"
)

type BetaAgentSessionOutcomeEvaluationListParams struct {
	// Return resources after this resource ID in the selected order.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// The maximum number of resources to return, between 1 and 100. Defaults to 20.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// The order in which resources are returned. Defaults to `desc`.
	//
	// Any of "asc", "desc".
	Order BetaAgentSessionOutcomeEvaluationListParamsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaAgentSessionOutcomeEvaluationListParams]'s query
// parameters as `url.Values`.
func (r BetaAgentSessionOutcomeEvaluationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The order in which resources are returned. Defaults to `desc`.
type BetaAgentSessionOutcomeEvaluationListParamsOrder string

const (
	BetaAgentSessionOutcomeEvaluationListParamsOrderAsc  BetaAgentSessionOutcomeEvaluationListParamsOrder = "asc"
	BetaAgentSessionOutcomeEvaluationListParamsOrderDesc BetaAgentSessionOutcomeEvaluationListParamsOrder = "desc"
)
