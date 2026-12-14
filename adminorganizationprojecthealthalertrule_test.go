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

func TestAdminOrganizationProjectHealthAlertRuleNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Admin.Organization.Projects.Health.AlertRules.New(
		context.TODO(),
		"x",
		openai.AdminOrganizationProjectHealthAlertRuleNewParams{
			Condition: openai.AdminOrganizationProjectHealthAlertRuleNewParamsConditionUnion{
				OfErrorRate: &openai.AdminOrganizationProjectHealthAlertRuleNewParamsConditionErrorRate{
					Threshold:     0,
					WindowSeconds: 300,
					StatusClass:   "all",
					StatusCodes:   []int64{0},
				},
			},
			Name:    "x",
			Enabled: openai.Bool(true),
			Filters: openai.AdminOrganizationProjectHealthAlertRuleNewParamsFilters{
				Models:            []string{"string"},
				ObservabilityTags: []string{"string"},
				ProjectIDs:        []string{"string"},
				ServiceTiers:      []string{"default"},
			},
			Notifications: openai.AdminOrganizationProjectHealthAlertRuleNewParamsNotifications{
				Email: openai.AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsEmail{
					Addresses:     []string{"string"},
					Enabled:       openai.Bool(true),
					OrgOwners:     openai.Bool(true),
					ProjectOwners: openai.Bool(true),
				},
				Webhook: openai.AdminOrganizationProjectHealthAlertRuleNewParamsNotificationsWebhook{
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

func TestAdminOrganizationProjectHealthAlertRuleGet(t *testing.T) {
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
	_, err := client.Admin.Organization.Projects.Health.AlertRules.Get(
		context.TODO(),
		"x",
		"alertrule_ecc2efdd09bd231a9ad9bd2aada37aa7",
	)
	if err != nil {
		var apierr *openai.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestAdminOrganizationProjectHealthAlertRuleUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Admin.Organization.Projects.Health.AlertRules.Update(
		context.TODO(),
		"x",
		"alertrule_ecc2efdd09bd231a9ad9bd2aada37aa7",
		openai.AdminOrganizationProjectHealthAlertRuleUpdateParams{
			ExpectedVersion: 1,
			Condition: openai.AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionUnion{
				OfErrorRate: &openai.AdminOrganizationProjectHealthAlertRuleUpdateParamsConditionErrorRate{
					Threshold:     0,
					WindowSeconds: 300,
					StatusClass:   "all",
					StatusCodes:   []int64{0},
				},
			},
			Enabled: openai.Bool(true),
			Filters: openai.AdminOrganizationProjectHealthAlertRuleUpdateParamsFilters{
				Models:            []string{"string"},
				ObservabilityTags: []string{"string"},
				ProjectIDs:        []string{"string"},
				ServiceTiers:      []string{"default"},
			},
			Name: openai.String("x"),
			Notifications: openai.AdminOrganizationProjectHealthAlertRuleUpdateParamsNotifications{
				Email: openai.AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsEmail{
					Addresses:     []string{"string"},
					Enabled:       openai.Bool(true),
					OrgOwners:     openai.Bool(true),
					ProjectOwners: openai.Bool(true),
				},
				Webhook: openai.AdminOrganizationProjectHealthAlertRuleUpdateParamsNotificationsWebhook{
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

func TestAdminOrganizationProjectHealthAlertRuleListWithOptionalParams(t *testing.T) {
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
	_, err := client.Admin.Organization.Projects.Health.AlertRules.List(
		context.TODO(),
		"x",
		openai.AdminOrganizationProjectHealthAlertRuleListParams{
			Enabled: openai.Bool(true),
			Limit:   openai.Int(1),
			Page:    openai.String("page"),
			Type:    openai.AdminOrganizationProjectHealthAlertRuleListParamsTypeErrorRate,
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

func TestAdminOrganizationProjectHealthAlertRuleDelete(t *testing.T) {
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
	_, err := client.Admin.Organization.Projects.Health.AlertRules.Delete(
		context.TODO(),
		"x",
		"alertrule_ecc2efdd09bd231a9ad9bd2aada37aa7",
		openai.AdminOrganizationProjectHealthAlertRuleDeleteParams{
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
