// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
)

// AdminOrganizationHealthService contains methods and other services that help
// with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationHealthService] method instead.
type AdminOrganizationHealthService struct {
	Options    []option.RequestOption
	Alerts     AdminOrganizationHealthAlertService
	AlertRules AdminOrganizationHealthAlertRuleService
}

// NewAdminOrganizationHealthService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAdminOrganizationHealthService(opts ...option.RequestOption) (r AdminOrganizationHealthService) {
	r = AdminOrganizationHealthService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.Alerts = NewAdminOrganizationHealthAlertService(opts...)
	r.AlertRules = NewAdminOrganizationHealthAlertRuleService(opts...)
	return
}
