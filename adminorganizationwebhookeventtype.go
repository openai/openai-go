// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"net/http"
	"slices"

	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
)

// AdminOrganizationWebhookEventTypeService contains methods and other services
// that help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationWebhookEventTypeService] method instead.
type AdminOrganizationWebhookEventTypeService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationWebhookEventTypeService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewAdminOrganizationWebhookEventTypeService(opts ...option.RequestOption) (r AdminOrganizationWebhookEventTypeService) {
	r = AdminOrganizationWebhookEventTypeService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Returns webhook event types visible to the authenticated organization.
func (r *AdminOrganizationWebhookEventTypeService) List(ctx context.Context, opts ...option.RequestOption) (res *OrganizationWebhookEventTypeList, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "organization/webhook_event_types"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}
