package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// ExternalNameConfigs contains all external name configurations for this
// provider.
var ExternalNameConfigs = map[string]config.ExternalName{
	"logfire_alert":                           config.IdentifierFromProvider,
	"logfire_channel":                         config.IdentifierFromProvider,
	"logfire_dashboard":                       config.IdentifierFromProvider,
	"logfire_gateway_endpoint":                config.IdentifierFromProvider,
	"logfire_gateway_project_spending_limits": config.IdentifierFromProvider,
	"logfire_gateway_spending_limits":         config.IdentifierFromProvider,
	"logfire_project":                         config.IdentifierFromProvider,
	"logfire_read_token":                      config.IdentifierFromProvider,
	"logfire_trust_policy":                    config.IdentifierFromProvider,
	"logfire_write_token":                     config.IdentifierFromProvider,
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs and sets the version of those resources to v1beta1
// assuming they will be tested.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
