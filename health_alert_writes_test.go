package openai_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	openai "github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/param"
)

func TestHealthAlertRuleVersionedWrites(t *testing.T) {
	for _, scope := range []string{"organization", "project"} {
		for _, method := range []string{"update", "reset", "reset-after-edit", "delete"} {
			t.Run(scope+"/"+method, func(t *testing.T) {
				var calls atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)
					if method != "delete" {
						var body map[string]json.RawMessage
						if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
							t.Error(err)
						}
						want := ""
						if method == "reset" || method == "reset-after-edit" {
							want = "{}"
						}
						if got := string(body["notifications"]); got != want {
							t.Errorf("notifications = %q, want %q", got, want)
						}
					}
					w.Header().Set("Retry-After-Ms", "1")
					w.WriteHeader(409)
				}))
				defer server.Close()
				client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAdminAPIKey("test"))
				ctx := context.Background()
				for _, want := range []int32{1, 3} {
					calls.Store(0)
					var opts []option.RequestOption
					if want == 1 {
						opts = append(opts, option.WithMaxRetries(0))
					}
					var err error
					if scope == "organization" {
						svc := client.Admin.Organization.Health.AlertRules
						if method == "delete" {
							_, err = svc.Delete(ctx, "rule", openai.AdminOrganizationHealthAlertRuleDeleteParams{ExpectedVersion: 1}, opts...)
						} else {
							body := openai.AdminOrganizationHealthAlertRuleUpdateParams{ExpectedVersion: 1}
							switch method {
							case "reset":
								body.Notifications = param.Present(body.Notifications)
							case "reset-after-edit":
								empty := body.Notifications.Webhook
								body.Notifications.Webhook.Enabled = openai.Bool(true)
								body.Notifications = param.Present(body.Notifications)
								body.Notifications.Webhook = empty
							}
							_, err = svc.Update(ctx, "rule", body, opts...)
						}
					} else {
						svc := client.Admin.Organization.Projects.Health.AlertRules
						if method == "delete" {
							_, err = svc.Delete(ctx, "proj", "rule", openai.AdminOrganizationProjectHealthAlertRuleDeleteParams{ExpectedVersion: 1}, opts...)
						} else {
							body := openai.AdminOrganizationProjectHealthAlertRuleUpdateParams{ExpectedVersion: 1}
							switch method {
							case "reset":
								body.Notifications = param.Present(body.Notifications)
							case "reset-after-edit":
								empty := body.Notifications.Webhook
								body.Notifications.Webhook.Enabled = openai.Bool(true)
								body.Notifications = param.Present(body.Notifications)
								body.Notifications.Webhook = empty
							}
							_, err = svc.Update(ctx, "proj", "rule", body, opts...)
						}
					}
					if err == nil || calls.Load() != want {
						t.Fatalf("got %d attempts, want %d: %v", calls.Load(), want, err)
					}
				}
			})
		}
	}
}
