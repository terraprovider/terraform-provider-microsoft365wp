package services

import (
	"context"
	"testing"

	"terraform-provider-microsoft365wp/workplace/generic"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// GitHub #42: MS Graph omits the agent identity collections of clientApplications when they are empty. A missing
// collection must be read as the default value [] (otherwise every plan shows a diff), while an empty set must still be
// written as an empty array.
func TestConditionalAccessPolicyAgentIdServicePrincipalsMissingReadsAsEmpty(t *testing.T) {
	ctx := context.Background()
	resp := resource.SchemaResponse{}
	ConditionalAccessPolicyResource.Schema(ctx, resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", resp.Diagnostics)
	}
	s := resp.Schema

	attributes := map[string]string{
		"include_agent_id_service_principals": "includeAgentIdServicePrincipals",
		"exclude_agent_id_service_principals": "excludeAgentIdServicePrincipals",
	}

	for _, tc := range []struct {
		name  string
		graph map[string]any
		want  map[string]int
	}{
		{
			"exclude missing",
			map[string]any{"includeAgentIdServicePrincipals": []any{"All"}},
			map[string]int{"include_agent_id_service_principals": 1, "exclude_agent_id_service_principals": 0},
		},
		{
			"both missing",
			map[string]any{"includeServicePrincipals": []any{"ServicePrincipalsInMyTenant"}},
			map[string]int{"include_agent_id_service_principals": 0, "exclude_agent_id_service_principals": 0},
		},
		{
			"both present",
			map[string]any{
				"includeAgentIdServicePrincipals": []any{"All"},
				"excludeAgentIdServicePrincipals": []any{"a", "b"},
			},
			map[string]int{"include_agent_id_service_principals": 1, "exclude_agent_id_service_principals": 2},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := diag.Diagnostics{}
			raw := map[string]any{"id": "x", "conditions": map[string]any{"clientApplications": tc.graph}}
			val := generic.ConvertOdataRawToTerraform(ctx, &diags, s, raw, "", nil, "x", false, nil)
			if diags.HasError() {
				t.Fatalf("diags: %v", diags)
			}

			back := generic.ConvertTerraformToOdataRaw(ctx, &diags, s, false, val, false, tfsdk.Config{}, nil, nil, "Plan")
			if diags.HasError() {
				t.Fatalf("diags: %v", diags)
			}
			sentApps, ok := back["conditions"].(map[string]any)["clientApplications"].(map[string]any)
			if !ok {
				t.Fatalf("clientApplications not sent: %#v", back)
			}

			for tfName, graphName := range attributes {
				path := tftypes.NewAttributePath().WithAttributeName("conditions").
					WithAttributeName("client_applications").WithAttributeName(tfName)
				got, _, err := tftypes.WalkAttributePath(val, path)
				if err != nil {
					t.Fatalf("%s: %v", path, err)
				}
				set := got.(tftypes.Value)
				var elements []tftypes.Value
				if err := set.As(&elements); err != nil {
					t.Fatalf("%s: As set: %v", tfName, err)
				}
				if set.IsNull() || len(elements) != tc.want[tfName] {
					t.Errorf("%s: got %v, want a non-null set with %d elements", tfName, set, tc.want[tfName])
				}
				if sent, ok := sentApps[graphName].([]any); !ok || len(sent) != tc.want[tfName] {
					t.Errorf("%s: sent %#v, want an array with %d elements", graphName, sentApps[graphName], tc.want[tfName])
				}
			}
		})
	}
}
