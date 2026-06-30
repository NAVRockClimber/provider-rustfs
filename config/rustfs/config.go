package rustfs

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures custom schema groupings
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("rustfs_bucket", func(r *config.Resource) {
		r.ShortGroup = "bucket"
	})

	p.AddResourceConfigurator("rustfs_policy", func(r *config.Resource) {
		r.ShortGroup = "policy"
	})

	p.AddResourceConfigurator("rustfs_serviceaccount", func(r *config.Resource) {
		r.ShortGroup = "iam"
	})
}
