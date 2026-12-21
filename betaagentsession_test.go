// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/internal/testutil"
	"github.com/openai/openai-go/v4/option"
)

func TestBetaAgentSessionNewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openai.NewClient(
		option.WithUnsafeAllowHTTP(),
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithAdminAPIKey("My Admin API Key"),
	)
	_, err := client.Beta.Agents.Sessions.New(context.TODO(), openai.BetaAgentSessionNewParams{
		AccessPrograms: openai.BetaAgentSessionNewParamsAccessPrograms{
			Cyber: "standard",
		},
		Agent: openai.BetaAgentSessionNewParamsAgent{
			Compaction: openai.BetaAgentSessionNewParamsAgentCompaction{
				Async: openai.Bool(true),
			},
			Experimental: openai.BetaAgentSessionNewParamsAgentExperimental{
				TimeAwareness: openai.Bool(true),
			},
			Instructions: openai.String("instructions"),
			Model:        openai.String("model"),
			MultiAgent: openai.MultiAgentConfigParam{
				Enabled:                openai.Bool(true),
				MaxConcurrentSubagents: openai.Int(1),
			},
			Reasoning: openai.AgentReasoningParam{
				Effort:  openai.AgentReasoningParamEffortNone,
				Summary: openai.AgentReasoningParamSummaryConcise,
			},
			ServiceTier: "auto",
			Text: openai.AgentTextParam{
				Format: openai.TextFormatParamUnion{
					OfParamText: &openai.TextFormatParamText{},
				},
				Verbosity: openai.AgentTextParamVerbosityLow,
			},
			Tools: []openai.AgentToolParamUnion{{
				OfParamFunction: &openai.AgentToolParamFunction{
					Description: "description",
					Name:        "name",
					Parameters: map[string]any{
						"foo": "bar",
					},
					Async:        openai.Bool(true),
					DeferLoading: openai.Bool(true),
				},
			}},
		},
		AgentID: openai.String("agent_123"),
		Environment: openai.EnvironmentParamUnion{
			OfParamNone: &openai.EnvironmentParamNone{},
		},
		Events: []openai.AgentSessionInputParamUnion{{
			OfParamAgentSessionInputSetOutcome: &openai.AgentSessionInputParamAgentSessionInputSetOutcome{
				Outcome: openai.AgentSessionInputParamAgentSessionInputSetOutcomeOutcome{
					Input: openai.AgentSessionInputParamAgentSessionInputSetOutcomeOutcomeInputUnion{
						OfString: openai.String("string"),
					},
					MaxIterations: 0,
					Model:         "model",
				},
			},
		}},
		ExpiresAfter: openai.AgentSessionExpirationParam{
			Minutes: 1,
		},
		Input: openai.BetaAgentSessionNewParamsInputUnion{
			OfString: openai.String("Hello"),
		},
		Metadata: map[string]string{
			"foo": "string",
		},
		PromptCacheOptions: openai.BetaAgentSessionNewParamsPromptCacheOptions{
			Ttl: "30m",
		},
		Review: openai.BetaAgentSessionNewParamsReviewNone,
		SpendControl: openai.BetaAgentSessionNewParamsSpendControl{
			Limit: openai.Int(1),
		},
		StreamOptions: openai.BetaAgentSessionNewParamsStreamOptions{
			IncludeObfuscation: openai.Bool(true),
		},
		VaultIDs: []string{"string"},
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaAgentSessionGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openai.NewClient(
		option.WithUnsafeAllowHTTP(),
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithAdminAPIKey("My Admin API Key"),
	)
	_, err := client.Beta.Agents.Sessions.Get(context.TODO(), "session_id")
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaAgentSessionUpdateWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openai.NewClient(
		option.WithUnsafeAllowHTTP(),
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithAdminAPIKey("My Admin API Key"),
	)
	_, err := client.Beta.Agents.Sessions.Update(
		context.TODO(),
		"session_id",
		openai.BetaAgentSessionUpdateParams{
			AccessPrograms: openai.BetaAgentSessionUpdateParamsAccessPrograms{
				Cyber: openai.String("standard"),
			},
			Agent: openai.BetaAgentSessionUpdateParamsAgent{
				Model: openai.String("model"),
				Reasoning: openai.BetaAgentSessionUpdateParamsAgentReasoning{
					Effort: openai.String("none"),
				},
				ServiceTier: openai.String("auto"),
				Tools: &[]openai.AgentToolParamUnion{{
					OfParamFunction: &openai.AgentToolParamFunction{
						Description: "description",
						Name:        "name",
						Parameters: map[string]any{
							"foo": "bar",
						},
						Async:        openai.Bool(true),
						DeferLoading: openai.Bool(true),
					},
				}},
			},
			ExpiresAfter: openai.AgentSessionExpirationParam{
				Minutes: 1,
			},
			Metadata: map[string]string{
				"foo": "string",
			},
			PromptCacheOptions: openai.BetaAgentSessionUpdateParamsPromptCacheOptions{
				Ttl: "30m",
			},
			Review: openai.BetaAgentSessionUpdateParamsReviewNone,
			SpendControl: openai.BetaAgentSessionUpdateParamsSpendControl{
				Limit: openai.Int(1),
			},
			VaultIDs: []string{"string"},
		},
	)
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaAgentSessionListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openai.NewClient(
		option.WithUnsafeAllowHTTP(),
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithAdminAPIKey("My Admin API Key"),
	)
	_, err := client.Beta.Agents.Sessions.List(context.TODO(), openai.BetaAgentSessionListParams{
		After:   openai.String("after"),
		AgentID: openai.String("agent_id"),
		Limit:   openai.Int(1),
		Metadata: &map[string]string{
			"foo": "string",
		},
		Order: openai.BetaAgentSessionListParamsOrderAsc,
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestBetaAgentSessionDelete(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openai.NewClient(
		option.WithUnsafeAllowHTTP(),
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
		option.WithAdminAPIKey("My Admin API Key"),
	)
	_, err := client.Beta.Agents.Sessions.Delete(context.TODO(), "session_id")
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
