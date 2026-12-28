package rum

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("datadog_rum_application", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "datadog"
		r.Kind = "RUMApplication"
		r.ShortGroup = "datadog"
	})
	p.AddResourceConfigurator("datadog_rum_exclusion_filter", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "datadog"
		r.Kind = "RUMExclusionFilter"
		r.ShortGroup = "datadog"
		r.References["application_id"] = config.Reference{
			TerraformName: "datadog_rum_application",
		}
	})
	p.AddResourceConfigurator("datadog_rum_metric", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "datadog"
		r.Kind = "RUMMetric"
		r.ShortGroup = "datadog"
	})
	p.AddResourceConfigurator("datadog_rum_retention_filter", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "datadog"
		r.Kind = "RUMRetentionFilter"
		r.ShortGroup = "datadog"
		r.References["application_id"] = config.Reference{
			TerraformName: "datadog_rum_application",
		}
	})
	p.AddResourceConfigurator("datadog_rum_retention_filters_order", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "datadog"
		r.Kind = "RUMRetentionFiltersOrder"
		r.ShortGroup = "datadog"
		r.References["application_id"] = config.Reference{
			TerraformName: "datadog_rum_application",
		}
		r.References["retention_filter_ids"] = config.Reference{
			TerraformName: "datadog_rum_retention_filter",
		}
		// The order exists as soon as the application does, so this resource is
		// only ever updated, never created, and an order given in initProvider
		// would silently be ignored. Upjet leaves identifier fields out of
		// initProvider.
		r.ExternalName.IdentifierFields = append(r.ExternalName.IdentifierFields, "retention_filter_ids")
		// The reference resolver sorts the IDs matched by a selector. No dashes
		// here: upjet drops everything up to the first one.
		r.MetaResource.ArgumentDocs["retention_filter_ids"] = "(List of String) RUM retention filter ID list. " +
			"The order of IDs in this attribute defines the order of RUM retention filters. " +
			"Must contain the IDs of all retention filters of the application, including the default ones. " +
			"Use retentionFilterIds or retentionFilterIdsRefs to choose the order: " +
			"retentionFilterIdsSelector sorts the matched filters by ID. " +
			"The order is only applied if the management policies include Update."
	})
	p.AddResourceConfigurator("datadog_rum_retention_quota", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "datadog"
		r.Kind = "RUMRetentionQuota"
		r.ShortGroup = "datadog"
		r.References["application_id"] = config.Reference{
			TerraformName: "datadog_rum_application",
		}
	})
	p.AddResourceConfigurator("datadog_rum_operation", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "datadog"
		r.Kind = "RUMOperation"
		r.ShortGroup = "datadog"
		r.References["application_id"] = config.Reference{
			TerraformName: "datadog_rum_application",
		}
	})
	p.AddResourceConfigurator("datadog_rum_operation_journey_link", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "datadog"
		r.Kind = "RUMOperationJourneyLink"
		r.ShortGroup = "datadog"
		r.References["operation_id"] = config.Reference{
			TerraformName: "datadog_rum_operation",
		}
	})
}
