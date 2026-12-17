package openai_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/param"
)

func TestOrganizationSettingsNullableResponses(t *testing.T) {
	for _, test := range []struct {
		name      string
		title     any
		slug      any
		desc      any
		creation  any
		hasValues bool
	}{
		{
			name: "values", title: "Synthetic organization", slug: "synthetic-organization", desc: "Synthetic description",
			creation: map[string]any{
				"service_account_keys":    map[string]bool{"allowed": true},
				"user_owned_project_keys": map[string]bool{"allowed": false},
			},
			hasValues: true,
		},
		{name: "null"},
	} {
		t.Run(test.name, func(t *testing.T) {
			profile := map[string]any{
				"object": "organization", "id": "org_synthetic", "created_at": 123, "personal": false,
				"title": test.title, "name": test.slug, "description": test.desc,
			}
			responses := map[string]any{
				"/organization": profile,
				"/organization/api_key_settings": map[string]any{
					"object": "organization.api_key_settings", "creation": test.creation,
				},
			}
			requests := make(chan string, 2)
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer synthetic-admin-key" {
					t.Error("unexpected organization settings request")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				response, ok := responses[r.URL.Path]
				if !ok {
					t.Errorf("unexpected path %q", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				requests <- r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Errorf("encode mock response: %v", err)
				}
			}))
			defer server.Close()
			client := openai.NewClient(option.WithBaseURL(server.URL), option.WithHTTPClient(server.Client()), option.WithAdminAPIKey("synthetic-admin-key"), option.WithMaxRetries(0))
			ctx := context.Background()
			organization, err := client.Admin.Organization.Get(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if test.hasValues {
				if organization.Title != test.title || organization.Name != test.slug || organization.Description != test.desc {
					t.Errorf("profile values dropped: title=%q name=%q description=%q", organization.Title, organization.Name, organization.Description)
				}
			} else if organization.JSON.Title.Raw() != "null" || organization.JSON.Name.Raw() != "null" || organization.JSON.Description.Raw() != "null" {
				t.Error("profile fields did not preserve explicit null")
			}
			settings, err := client.Admin.Organization.GetAPIKeySettings(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if test.hasValues {
				if !settings.JSON.Creation.Valid() || !settings.Creation.ServiceAccountKeys.Allowed || settings.Creation.UserOwnedProjectKeys.Allowed {
					t.Errorf("creation values dropped: %+v", settings.Creation)
				}
			} else if settings.JSON.Creation.Raw() != "null" {
				t.Error("creation did not preserve explicit null")
			}
			close(requests)
			if len(requests) != 2 || <-requests != "/organization" || <-requests != "/organization/api_key_settings" {
				t.Error("expected each organization settings endpoint to receive one request")
			}
		})
	}
}

func TestOrganizationSettingsPreservePublishedServiceFields(t *testing.T) {
	service := reflect.TypeOf(openai.AdminOrganizationService{})
	fields := []string{
		"Options",
		"AuditLogs",
		"AdminAPIKeys",
		"Usage",
		"Invites",
		"Users",
		"Groups",
		"Roles",
		"DataRetention",
		"WorkloadIdentityProviders",
		"ExternalStorage",
		"SpendLimit",
		"SpendAlerts",
		"Certificates",
		"Projects",
		"ExternalKeys",
		"Health",
		"TextWatermarking",
		"APIKeyExpiryPolicy",
		"Webhooks",
	}
	if service.NumField() != len(fields) {
		t.Fatalf("organization service has %d fields, want %d", service.NumField(), len(fields))
	}
	for i, want := range fields {
		if got := service.Field(i).Name; got != want {
			t.Errorf("organization service field %d is %s, want %s", i, got, want)
		}
	}
}

func TestOrganizationSettingsValidateUpdateAlternatives(t *testing.T) {
	type request struct {
		path string
		body map[string]any
	}
	requests := make(chan request, 20)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method %s", r.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		requests <- request{path: r.URL.Path, body: body}
		w.Header().Set("Content-Type", "application/json")
		response := `{"object":"organization.api_key_settings","creation":null}`
		if r.URL.Path == "/organization" {
			response = `{"object":"organization","id":"org_test","created_at":1,"personal":false}`
		}
		if _, err := w.Write([]byte(response)); err != nil {
			t.Errorf("write mock response: %v", err)
		}
	}))
	defer server.Close()
	client := openai.NewClient(option.WithBaseURL(server.URL), option.WithHTTPClient(server.Client()), option.WithAdminAPIKey("synthetic-admin-key"), option.WithMaxRetries(0))
	ctx := context.Background()
	organization := client.Admin.Organization
	for _, input := range []openai.AdminOrganizationUpdateParams{
		{},
		{Description: param.Null[string](), Title: param.Null[string]()},
	} {
		if _, err := organization.Update(ctx, input); err == nil || len(requests) != 0 {
			t.Fatalf("invalid profile update dispatched a request or did not fail: %v", err)
		}
	}
	type creation = openai.AdminOrganizationUpdateAPIKeySettingsParamsCreation
	type servicePolicy = openai.AdminOrganizationUpdateAPIKeySettingsParamsCreationServiceAccountKeys
	type userPolicy = openai.AdminOrganizationUpdateAPIKeySettingsParamsCreationUserOwnedProjectKeys
	for _, input := range []creation{
		{},
		{ServiceAccountKeys: param.Override[servicePolicy](nil), UserOwnedProjectKeys: param.Override[userPolicy](nil)},
		param.Override[creation](nil),
	} {
		if _, err := organization.UpdateAPIKeySettings(ctx, openai.AdminOrganizationUpdateAPIKeySettingsParams{Creation: input}); err == nil || len(requests) != 0 {
			t.Fatalf("invalid key-policy update dispatched a request or did not fail: %v", err)
		}
	}
	check := func(path, body string) {
		t.Helper()
		if len(requests) != 1 {
			t.Fatalf("expected one request, got %d", len(requests))
		}
		got := <-requests
		var want map[string]any
		if err := json.Unmarshal([]byte(body), &want); err != nil {
			t.Fatal(err)
		}
		if got.path != path || !reflect.DeepEqual(got.body, want) {
			t.Errorf("got %s %v, want %s %v", got.path, got.body, path, want)
		}
	}
	for _, test := range []struct {
		input openai.AdminOrganizationUpdateParams
		body  string
	}{
		{openai.AdminOrganizationUpdateParams{Description: openai.String("")}, `{"description":""}`},
		{openai.AdminOrganizationUpdateParams{Title: openai.String("New")}, `{"title":"New"}`},
		{openai.AdminOrganizationUpdateParams{Description: openai.String(""), Title: openai.String("New")}, `{"description":"","title":"New"}`},
	} {
		if _, err := organization.Update(ctx, test.input); err != nil {
			t.Fatal(err)
		}
		check("/organization", test.body)
	}
	if _, err := organization.Update(ctx, openai.AdminOrganizationUpdateParams{}, option.WithJSONSet("title", "From option")); err != nil {
		t.Fatal(err)
	}
	check("/organization", `{"title":"From option"}`)
	if _, err := organization.Update(ctx, openai.AdminOrganizationUpdateParams{Title: openai.String("Deleted")}, option.WithJSONDel("title")); err == nil || len(requests) != 0 {
		t.Fatalf("invalid replaced profile dispatched a request or did not fail: %v", err)
	}

	policyBody := `{"creation":{"service_account_keys":{"allowed":false}}}`
	if _, err := organization.UpdateAPIKeySettings(ctx, openai.AdminOrganizationUpdateAPIKeySettingsParams{},
		option.WithRequestBody("application/json", []byte(policyBody))); err != nil {
		t.Fatal(err)
	}
	check("/organization/api_key_settings", policyBody)
	if _, err := organization.UpdateAPIKeySettings(ctx, openai.AdminOrganizationUpdateAPIKeySettingsParams{},
		option.WithRequestBody("application/json", strings.NewReader(policyBody))); err != nil {
		t.Fatal(err)
	}
	check("/organization/api_key_settings", policyBody)

	service := servicePolicy{Allowed: openai.Bool(false)}
	user := userPolicy{Allowed: openai.Bool(true)}
	for _, test := range []struct {
		input creation
		body  string
	}{
		{creation{ServiceAccountKeys: service}, `{"creation":{"service_account_keys":{"allowed":false}}}`},
		{creation{UserOwnedProjectKeys: user}, `{"creation":{"user_owned_project_keys":{"allowed":true}}}`},
		{creation{ServiceAccountKeys: service, UserOwnedProjectKeys: user}, `{"creation":{"service_account_keys":{"allowed":false},"user_owned_project_keys":{"allowed":true}}}`},
	} {
		if _, err := organization.UpdateAPIKeySettings(ctx, openai.AdminOrganizationUpdateAPIKeySettingsParams{Creation: test.input}); err != nil {
			t.Fatal(err)
		}
		check("/organization/api_key_settings", test.body)
	}
}
