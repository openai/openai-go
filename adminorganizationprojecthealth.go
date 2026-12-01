// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"github.com/openai/openai-go/v3/internal/requestconfig"
	"github.com/openai/openai-go/v3/option"
)

// AdminOrganizationProjectHealthService contains methods and other services that
// help with interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAdminOrganizationProjectHealthService] method instead.
type AdminOrganizationProjectHealthService struct {
	Options    []option.RequestOption
	Alerts     AdminOrganizationProjectHealthAlertService
	AlertRules AdminOrganizationProjectHealthAlertRuleService
}

// NewAdminOrganizationProjectHealthService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewAdminOrganizationProjectHealthService(opts ...option.RequestOption) (r AdminOrganizationProjectHealthService) {
	r = AdminOrganizationProjectHealthService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.Alerts = NewAdminOrganizationProjectHealthAlertService(opts...)
	r.AlertRules = NewAdminOrganizationProjectHealthAlertRuleService(opts...)
	return
}
