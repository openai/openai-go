// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/internal/testutil"
	"github.com/openai/openai-go/v4/option"
)

func TestImageNewVariationWithOptionalParams(t *testing.T) {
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
	_, err := client.Images.NewVariation(context.TODO(), openai.ImageNewVariationParams{
		Image:          io.Reader(bytes.NewBuffer([]byte("Example data"))),
		Model:          openai.ImageModel("gpt-image-1.5"),
		N:              openai.Int(1),
		ResponseFormat: openai.ImageNewVariationParamsResponseFormatURL,
		Size:           openai.ImageNewVariationParamsSize1024x1024,
		User:           openai.String("user-1234"),
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestImageEditWithOptionalParams(t *testing.T) {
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
	_, err := client.Images.Edit(context.TODO(), openai.ImageEditParams{
		Image: openai.ImageEditParamsImageUnion{
			OfFile: io.Reader(bytes.NewBuffer([]byte("Example data"))),
		},
		Prompt:             "Add a watercolor effect to this image",
		Background:         openai.ImageEditParamsBackgroundTransparent,
		Complexity:         openai.ImageEditParamsComplexityLow,
		EncryptedEditState: openai.String("encrypted_edit_state"),
		FrameCount:         openai.Int(2),
		FrameDurationMs:    openai.Int(20),
		InputFidelity:      openai.ImageEditParamsInputFidelityHigh,
		Markup:             io.Reader(bytes.NewBuffer([]byte("Example data"))),
		Mask:               io.Reader(bytes.NewBuffer([]byte("Example data"))),
		Model:              openai.ImageModelGPTImage2_6Flare,
		Moderation:         openai.ImageEditParamsModerationAuto,
		N:                  openai.Int(1),
		OutputCompression:  openai.Int(100),
		OutputFormat:       openai.ImageEditParamsOutputFormatPNG,
		PartialImages:      openai.Int(1),
		Quality:            openai.ImageEditParamsQualityHigh,
		ResponseFormat:     openai.ImageEditParamsResponseFormatURL,
		SafetyIdentifier:   openai.String("user-1234"),
		Size:               openai.ImageEditParamsSize1024x1024,
		Svg: openai.ImageEditParamsSvg{
			Model: openai.String("x"),
			Reasoning: openai.ImageEditParamsSvgReasoning{
				Effort: "none",
			},
		},
		User: openai.String("user-1234"),
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestImageGenerateWithOptionalParams(t *testing.T) {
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
	_, err := client.Images.Generate(context.TODO(), openai.ImageGenerateParams{
		Prompt:            "A cute baby sea otter",
		Background:        openai.ImageGenerateParamsBackgroundTransparent,
		Complexity:        openai.ImageGenerateParamsComplexityLow,
		FrameCount:        openai.Int(2),
		FrameDurationMs:   openai.Int(20),
		Model:             openai.ImageModelGPTImage2_6Flare,
		Moderation:        openai.ImageGenerateParamsModerationLow,
		N:                 openai.Int(1),
		OutputCompression: openai.Int(100),
		OutputFormat:      openai.ImageGenerateParamsOutputFormatPNG,
		PartialImages:     openai.Int(1),
		Quality:           openai.ImageGenerateParamsQualityMedium,
		ResponseFormat:    openai.ImageGenerateParamsResponseFormatURL,
		SafetyIdentifier:  openai.String("user-1234"),
		Size:              openai.ImageGenerateParamsSize1024x1024,
		Style:             openai.ImageGenerateParamsStyleVivid,
		Svg: openai.ImageGenerateParamsSvg{
			Model: "x",
			Reasoning: openai.ImageGenerateParamsSvgReasoning{
				Effort: "none",
			},
		},
		User: openai.String("user-1234"),
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
