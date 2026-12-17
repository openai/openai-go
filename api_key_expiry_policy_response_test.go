package openai_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/respjson"
)

func TestAPIKeyExpiryPolicyResponses(t *testing.T) {
	for _, tc := range []struct {
		name, org, project         string
		orgLimit, saved, effective int64
		source                     string
	}{
		{
			name:    "optional",
			org:     `{"object":"organization.api_key_expiry_policy","max_expiry_seconds":null}`,
			project: `{"object":"project.api_key_expiry_policy","max_expiry_seconds":null,"effective_max_expiry_seconds":null}`,
		},
		{
			name:     "inherited",
			org:      `{"object":"organization.api_key_expiry_policy","max_expiry_seconds":90061}`,
			project:  `{"object":"project.api_key_expiry_policy","max_expiry_seconds":null,"effective_max_expiry_seconds":{"value":90061,"source":"organization"}}`,
			orgLimit: 90061, effective: 90061, source: "organization",
		},
		{
			name:     "project",
			org:      `{"object":"organization.api_key_expiry_policy","max_expiry_seconds":90061}`,
			project:  `{"object":"project.api_key_expiry_policy","max_expiry_seconds":123,"effective_max_expiry_seconds":{"value":123,"source":"project"}}`,
			orgLimit: 90061, saved: 123, effective: 123, source: "project",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer test-admin-key" {
					http.Error(w, "expected an Admin key GET", http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				var body string
				switch r.URL.Path {
				case "/organization/api_key_expiry_policy":
					body = tc.org
				case "/organization/projects/proj_example/api_key_expiry_policy":
					body = tc.project
				default:
					http.NotFound(w, r)
					return
				}
				if _, err := io.WriteString(w, body); err != nil {
					t.Errorf("write policy: %v", err)
				}
			}))
			defer server.Close()
			c := openai.NewClient(option.WithBaseURL(server.URL), option.WithHTTPClient(server.Client()),
				option.WithAPIKey("test-project-key"), option.WithAdminAPIKey("test-admin-key"))

			org, err := c.Admin.Organization.APIKeyExpiryPolicy.Get(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			checkField := func(field respjson.Field, present bool) {
				t.Helper()
				if field.Valid() != present || (!present && field.Raw() != "null") {
					t.Errorf("expected populated=%t, got %q", present, field.Raw())
				}
			}
			checkField(org.JSON.MaxExpirySeconds, tc.orgLimit != 0)
			if org.MaxExpirySeconds != tc.orgLimit {
				t.Errorf("incorrect organization limit: %s", org.JSON.MaxExpirySeconds.Raw())
			}

			p, err := c.Admin.Organization.Projects.APIKeyExpiryPolicy.Get(t.Context(), "proj_example")
			if err != nil {
				t.Fatal(err)
			}
			checkField(p.JSON.MaxExpirySeconds, tc.saved != 0)
			checkField(p.JSON.EffectiveMaxExpirySeconds, tc.effective != 0)
			if p.MaxExpirySeconds != tc.saved {
				t.Errorf("incorrect saved project limit: %s", p.JSON.MaxExpirySeconds.Raw())
			}
			e := p.EffectiveMaxExpirySeconds
			if e.Value != tc.effective || e.Source != tc.source || e.JSON.Value.Valid() != (tc.effective != 0) || e.JSON.Source.Valid() != (tc.source != "") {
				t.Errorf("incorrect effective limit: %s", p.JSON.EffectiveMaxExpirySeconds.Raw())
			}
		})
	}
}
