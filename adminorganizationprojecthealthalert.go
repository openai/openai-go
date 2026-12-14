// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
)

// AdminOrganizationProjectHealthAlertService contains methods and other services
// that help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationProjectHealthAlertService] method instead.
type AdminOrganizationProjectHealthAlertService struct {
	Options []option.RequestOption
}

// NewAdminOrganizationProjectHealthAlertService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewAdminOrganizationProjectHealthAlertService(opts ...option.RequestOption) (r AdminOrganizationProjectHealthAlertService) {
	r = AdminOrganizationProjectHealthAlertService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Retrieve a retained notification owned by this project using an organization
// Admin API key.
func (r *AdminOrganizationProjectHealthAlertService) Get(ctx context.Context, projectID string, alertID string, opts ...option.RequestOption) (res *HealthAlert, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithAdminAPIKeyAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if projectID == "" {
		err = errors.New("missing required project_id parameter")
		return nil, err
	}
	if alertID == "" {
		err = errors.New("missing required alert_id parameter")
		return nil, err
	}
	path := requestconfig.FormatPath("organization/projects/%s/health/alerts/%s", projectID, alertID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}
