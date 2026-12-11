// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package responses_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/internal/testutil"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"
	"github.com/openai/openai-go/v4/shared"
)

func TestResponseNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Responses.New(context.TODO(), responses.ResponseNewParams{
		AccessPrograms: responses.ResponseNewParamsAccessPrograms{
			Cyber: "standard",
		},
		Background: openai.Bool(true),
		BackgroundOptions: responses.ResponseNewParamsBackgroundOptions{
			CompletionWindow: "soonest",
			ContinuationID:   openai.String("continuation_id"),
		},
		ContextManagement: []responses.ResponseNewParamsContextManagement{{
			Type:             "compaction",
			CompactThreshold: openai.Int(1000),
		}},
		Conversation: responses.ResponseNewParamsConversationUnion{
			OfString: openai.String("string"),
		},
		Image: responses.ResponseNewParamsImage{
			ContextCompression: "auto",
		},
		Include: []responses.ResponseIncludable{responses.ResponseIncludableFileSearchCallResults},
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String("Write a one-sentence bedtime story about a unicorn."),
		},
		Instructions:    openai.String("instructions"),
		MaxOutputTokens: openai.Int(16),
		MaxToolCalls:    openai.Int(0),
		Metadata: shared.Metadata{
			"foo": "string",
		},
		Model: shared.ResponsesModel("gpt-6.3-astra"),
		Moderation: responses.ResponseNewParamsModeration{
			Model: "model",
			Policy: responses.ResponseNewParamsModerationPolicy{
				Input: responses.ResponseNewParamsModerationPolicyInput{
					Mode: "score",
				},
				Output: responses.ResponseNewParamsModerationPolicyOutput{
					Mode: "score",
				},
			},
		},
		ParallelToolCalls:  openai.Bool(true),
		PreviousResponseID: openai.String("previous_response_id"),
		Prompt: responses.ResponsePromptParam{
			ID: "id",
			Variables: map[string]responses.ResponsePromptVariableUnionParam{
				"foo": {
					OfString: openai.String("string"),
				},
			},
			Version: openai.String("version"),
		},
		PromptCacheKey: openai.String("prompt-cache-key-1234"),
		PromptCacheOptions: responses.ResponseNewParamsPromptCacheOptions{
			ComparisonResponseID: openai.String("resp_123"),
			Mode:                 "implicit",
			Prewarm:              openai.Bool(true),
			Ttl:                  "30m",
		},
		PromptCacheRetention: responses.ResponseNewParamsPromptCacheRetentionInMemory,
		Reasoning: shared.ReasoningParam{
			Context: shared.ReasoningContextAuto,
			Effort:  shared.ReasoningEffortNone,
			Experimental: shared.ReasoningExperimentalParam{
				Persistent: shared.ReasoningExperimentalPersistentParam{
					Deadline: "24h",
				},
			},
			GenerateSummary: shared.ReasoningGenerateSummaryAuto,
			Mode:            shared.ReasoningModeStandard,
			Summary:         shared.ReasoningSummaryAuto,
		},
		SafetyIdentifier: openai.String("safety-identifier-1234"),
		ServiceTier:      responses.ResponseNewParamsServiceTierAuto,
		StorageRouting: responses.ResponseNewParamsStorageRouting{
			RoutingKey: openai.String("x"),
		},
		Store: openai.Bool(true),
		StreamOptions: responses.ResponseNewParamsStreamOptions{
			IncludeObfuscation: openai.Bool(true),
		},
		Temperature: openai.Float(1),
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigUnionParam{
				OfText: &shared.ResponseFormatTextParam{},
			},
			Verbosity: responses.ResponseTextConfigVerbosityLow,
		},
		ToolChoice: responses.ResponseNewParamsToolChoiceUnion{
			OfToolChoiceMode: openai.Opt(responses.ToolChoiceOptionsNone),
		},
		Tools: []responses.ToolUnionParam{{
			OfFunction: &responses.FunctionToolParam{
				Name: "name",
				Parameters: map[string]any{
					"foo": "bar",
				},
				Strict:         openai.Bool(true),
				AllowedCallers: []string{"direct"},
				Async:          openai.Bool(true),
				DeferLoading:   openai.Bool(true),
				Description:    openai.String("description"),
				OutputSchema: map[string]any{
					"foo": "bar",
				},
			},
		}},
		TopLogprobs: openai.Int(0),
		TopP:        openai.Float(1),
		Truncation:  responses.ResponseNewParamsTruncationAuto,
		User:        openai.String("user-1234"),
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestResponseGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Responses.Get(
		context.TODO(),
		"resp_677efb5139a88190b512bc3fef8e535d",
		responses.ResponseGetParams{
			Include:            []responses.ResponseIncludable{responses.ResponseIncludableFileSearchCallResults},
			IncludeObfuscation: openai.Bool(true),
			StartingAfter:      openai.Int(0),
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

func TestResponseDelete(t *testing.T) {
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
	err := client.Responses.Delete(context.TODO(), "resp_677efb5139a88190b512bc3fef8e535d")
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestResponseCancel(t *testing.T) {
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
	_, err := client.Responses.Cancel(context.TODO(), "resp_677efb5139a88190b512bc3fef8e535d")
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestResponseCompactWithOptionalParams(t *testing.T) {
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
	_, err := client.Responses.Compact(context.TODO(), responses.ResponseCompactParams{
		Model: responses.ResponseCompactParamsModelGPT6Astra,
		Image: responses.ResponseCompactParamsImage{
			ContextCompression: "auto",
		},
		Input: responses.ResponseCompactParamsInputUnion{
			OfString: openai.String("string"),
		},
		Instructions:       openai.String("instructions"),
		PreviousResponseID: openai.String("resp_123"),
		PromptCacheKey:     openai.String("prompt_cache_key"),
		PromptCacheOptions: responses.ResponseCompactParamsPromptCacheOptions{
			Mode: "implicit",
			Ttl:  "30m",
		},
		PromptCacheRetention: responses.ResponseCompactParamsPromptCacheRetentionInMemory,
		Reasoning: shared.ReasoningParam{
			Context: shared.ReasoningContextAuto,
			Effort:  shared.ReasoningEffortNone,
			Experimental: shared.ReasoningExperimentalParam{
				Persistent: shared.ReasoningExperimentalPersistentParam{
					Deadline: "24h",
				},
			},
			GenerateSummary: shared.ReasoningGenerateSummaryAuto,
			Mode:            shared.ReasoningModeStandard,
			Summary:         shared.ReasoningSummaryAuto,
		},
		SafetyIdentifier: openai.String("safety_identifier"),
		ServiceTier:      responses.ResponseCompactParamsServiceTierAuto,
		Tools: []responses.ToolUnionParam{{
			OfFunction: &responses.FunctionToolParam{
				Name: "name",
				Parameters: map[string]any{
					"foo": "bar",
				},
				Strict:         openai.Bool(true),
				AllowedCallers: []string{"direct"},
				Async:          openai.Bool(true),
				DeferLoading:   openai.Bool(true),
				Description:    openai.String("description"),
				OutputSchema: map[string]any{
					"foo": "bar",
				},
			},
		}},
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
