// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/internal/testutil"
	"github.com/openai/openai-go/v3/option"
)

func TestAdminOrganizationHealthAlertRuleNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Admin.Organization.Health.AlertRules.New(context.TODO(), openai.AdminOrganizationHealthAlertRuleNewParams{
		Condition: openai.AdminOrganizationHealthAlertRuleNewParamsConditionUnion{
			OfErrorRate: &openai.AdminOrganizationHealthAlertRuleNewParamsConditionErrorRate{
				Threshold:     0,
				WindowSeconds: 300,
				StatusClass:   "all",
				StatusCodes:   []int64{0},
			},
		},
		Name:    "x",
		Enabled: openai.Bool(true),
		Filters: openai.AdminOrganizationHealthAlertRuleNewParamsFilters{
			Models:            []string{"string"},
			ObservabilityTags: []string{"string"},
			ProjectIDs:        []string{"string"},
			ServiceTiers:      []string{"default"},
		},
		Notifications: openai.AdminOrganizationHealthAlertRuleNewParamsNotifications{
			Email: openai.AdminOrganizationHealthAlertRuleNewParamsNotificationsEmail{
				Addresses:     []string{"string"},
				Enabled:       openai.Bool(true),
				OrgOwners:     openai.Bool(true),
				ProjectOwners: openai.Bool(true),
			},
			Webhook: openai.AdminOrganizationHealthAlertRuleNewParamsNotificationsWebhook{
				Enabled: openai.Bool(true),
			},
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

func TestAdminOrganizationHealthAlertRuleGet(t *testing.T) {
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
	_, err := client.Admin.Organization.Health.AlertRules.Get(context.TODO(), "alertrule_ecc2efdd09bd231a9ad9bd2aada37aa7")
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAdminOrganizationHealthAlertRuleUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Admin.Organization.Health.AlertRules.Update(
		context.TODO(),
		"alertrule_ecc2efdd09bd231a9ad9bd2aada37aa7",
		openai.AdminOrganizationHealthAlertRuleUpdateParams{
			ExpectedVersion: 1,
			Condition: openai.AdminOrganizationHealthAlertRuleUpdateParamsConditionUnion{
				OfErrorRate: &openai.AdminOrganizationHealthAlertRuleUpdateParamsConditionErrorRate{
					Threshold:     0,
					WindowSeconds: 300,
					StatusClass:   "all",
					StatusCodes:   []int64{0},
				},
			},
			Enabled: openai.Bool(true),
			Filters: openai.AdminOrganizationHealthAlertRuleUpdateParamsFilters{
				Models:            []string{"string"},
				ObservabilityTags: []string{"string"},
				ProjectIDs:        []string{"string"},
				ServiceTiers:      []string{"default"},
			},
			Name: openai.String("x"),
			Notifications: openai.AdminOrganizationHealthAlertRuleUpdateParamsNotifications{
				Email: openai.AdminOrganizationHealthAlertRuleUpdateParamsNotificationsEmail{
					Addresses:     []string{"string"},
					Enabled:       openai.Bool(true),
					OrgOwners:     openai.Bool(true),
					ProjectOwners: openai.Bool(true),
				},
				Webhook: openai.AdminOrganizationHealthAlertRuleUpdateParamsNotificationsWebhook{
					Enabled: openai.Bool(true),
				},
			},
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

func TestAdminOrganizationHealthAlertRuleListWithOptionalParams(t *testing.T) {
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
	_, err := client.Admin.Organization.Health.AlertRules.List(context.TODO(), openai.AdminOrganizationHealthAlertRuleListParams{
		Enabled: openai.Bool(true),
		Limit:   openai.Int(1),
		Page:    openai.String("page"),
		Type:    openai.AdminOrganizationHealthAlertRuleListParamsTypeErrorRate,
	})
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAdminOrganizationHealthAlertRuleDelete(t *testing.T) {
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
	_, err := client.Admin.Organization.Health.AlertRules.Delete(
		context.TODO(),
		"alertrule_ecc2efdd09bd231a9ad9bd2aada37aa7",
		openai.AdminOrganizationHealthAlertRuleDeleteParams{
			ExpectedVersion: 1,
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
