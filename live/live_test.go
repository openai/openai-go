// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package live_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/internal/testutil"
	"github.com/openai/openai-go/v4/live"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/shared/constant"
)

func TestLiveNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Live.New(context.TODO(), live.LiveNewParams{
		Session: live.MediaSessionConfigParam{
			Model: live.MediaSessionConfigModelGPTLive1_2,
			Audio: live.MediaSessionConfigAudioParam{
				Output: live.MediaSessionConfigAudioOutputParam{
					GainDb: openai.Float(0),
					Voice: live.MediaSessionConfigAudioOutputVoiceUnionParam{
						OfBuiltIn: openai.Opt(live.BuiltInVoiceAlloy),
					},
				},
			},
			Client: live.ClientConfigParam{
				DataChannel: live.DataChannelConfigParam{
					AllowedClientEvents: live.DataChannelConfigAllowedClientEventsUnionParam{
						OfAll: constant.ValueOf[constant.All](),
					},
					AllowedServerEvents: live.DataChannelConfigAllowedServerEventsUnionParam{
						OfAll: constant.ValueOf[constant.All](),
					},
				},
			},
			Delegation: live.MediaSessionConfigDelegationUnionParam{
				OfClient: &live.ClientDelegationParam{
					AcknowledgementDelayMs: openai.Int(0),
				},
			},
			IdleTimeoutS: openai.Int(5),
			Input: []live.InitialItemUnionParam{{
				OfDeveloper: &live.InitialItemDeveloperParam{
					Content: []live.InitialItemDeveloperContentParam{{
						Text: "text",
						Type: "input_text",
					}},
					ID:     openai.String("id"),
					Status: "incomplete",
					Type:   "message",
				},
			}},
			Instructions:     openai.String("instructions"),
			SafetyIdentifier: openai.String("safety_identifier"),
			SpeechEagerness:  live.SpeechEagernessLow,
			Store:            openai.Bool(true),
			Triggers: []live.DecisionTriggerParam{{
				Decisions: live.DecisionTriggerDecisionsParam{
					Questions: []live.DecisionQuestionUnionParam{{
						OfChoice: &live.DecisionQuestionChoiceParam{
							Choices: []live.DecisionChoiceOptionParam{{
								Value: live.DecisionChoiceOptionValueUnionParam{
									OfBool: openai.Bool(false),
								},
								Description: openai.String("description"),
							}, {
								Value: live.DecisionChoiceOptionValueUnionParam{
									OfBool: openai.Bool(true),
								},
								Description: openai.String("description"),
							}},
							Instructions: live.DecisionQuestionInstructionsUnionParam{
								OfString: openai.String("string"),
							},
							Name: openai.String("name"),
						},
					}},
				},
				EventType: live.DecisionTriggerEventTypeSessionInputTranscriptDelta,
			}},
			WakePolicy: live.MediaSessionConfigWakePolicyParam{
				VadThreshold: openai.Float(0),
			},
		},
		Transport: live.LiveNewParamsTransport{
			Sdp: "x",
		},
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
