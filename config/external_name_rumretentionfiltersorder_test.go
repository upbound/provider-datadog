/*
Copyright 2026 Upbound Inc.
*/

package config

import (
	"context"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/google/go-cmp/cmp"
	"github.com/terraform-providers/terraform-provider-datadog/datadog"
	"github.com/terraform-providers/terraform-provider-datadog/datadog/fwprovider"
)

// The external name starts out as the name of the managed resource. The id must
// resolve to the application id regardless, because the upstream Read never
// fills it in.
func TestRUMRetentionFiltersOrderExternalName(t *testing.T) {
	const applicationID = "573fb00e-e1be-11f1-8729-2ee1bd86e8ac"
	externalName := terraformPluginFrameworkExternalNameConfigs["datadog_rum_retention_filters_order"]

	type want struct {
		id           string
		externalName string
	}
	cases := map[string]struct {
		args string
		want want
	}{
		"ExternalNameFromMetadataName": {
			args: "my-order",
			want: want{id: applicationID, externalName: applicationID},
		},
		"ExternalNameFromState": {
			args: applicationID,
			want: want{id: applicationID, externalName: applicationID},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			id, err := externalName.GetIDFn(context.Background(), tc.args, map[string]any{"application_id": applicationID}, nil)
			if err != nil {
				t.Fatalf("GetIDFn(...): unexpected error: %v", err)
			}
			got, err := externalName.GetExternalNameFn(map[string]any{"id": id})
			if err != nil {
				t.Fatalf("GetExternalNameFn(...): unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want, want{id: id, externalName: got}, cmp.AllowUnexported(want{})); diff != "" {
				t.Errorf("id and external name: -want, +got:\n%s", diff)
			}
		})
	}
}

// The resource always exists, so values in initProvider would never be applied.
// Upjet leaves identifier fields out of initProvider.
func TestRUMRetentionFiltersOrderNotInInitProvider(t *testing.T) {
	cluster, err := GetProvider(datadog.Provider(), fwprovider.New(), false)
	if err != nil {
		t.Fatalf("GetProvider(...): unexpected error: %v", err)
	}
	namespaced, err := GetProviderNamespaced(datadog.Provider(), fwprovider.New(), false)
	if err != nil {
		t.Fatalf("GetProviderNamespaced(...): unexpected error: %v", err)
	}
	for scope, p := range map[string]*ujconfig.Provider{"Cluster": cluster, "Namespaced": namespaced} {
		t.Run(scope, func(t *testing.T) {
			got := p.Resources["datadog_rum_retention_filters_order"].ExternalName.IdentifierFields
			want := []string{"application_id", "retention_filter_ids"}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("IdentifierFields: -want, +got:\n%s", diff)
			}
		})
	}
}
