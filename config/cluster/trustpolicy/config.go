package trustpolicy

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the cluster-scoped TrustPolicy resource.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("logfire_trust_policy", func(r *config.Resource) {
		r.ShortGroup = "trustpolicy"
		r.Kind = "TrustPolicy"
		if r.References == nil {
			r.References = make(map[string]config.Reference)
		}
		r.References["project_id"] = config.Reference{
			TerraformName: "logfire_project",
		}
	})
}
