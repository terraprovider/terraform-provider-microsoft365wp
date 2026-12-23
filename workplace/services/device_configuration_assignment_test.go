package services

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"terraform-provider-microsoft365wp/workplace/external/msgraph"
	"terraform-provider-microsoft365wp/workplace/generic"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	dcaTestPolicyId = "11111111-1111-1111-1111-111111111111"
	dcaTestGroupId  = "22222222-2222-2222-2222-222222222222"
	dcaTestId       = dcaTestPolicyId + "_" + dcaTestGroupId
	dcaTestPath     = "/beta/deviceManagement/deviceConfigurations/" + dcaTestPolicyId + "/assignments"
	dcaTestItem     = `{"id":"` + dcaTestId + `","source":"direct","sourceId":"` + dcaTestPolicyId + `","intent":"apply","target":{` +
		`"@odata.type":"#microsoft.graph.exclusionGroupAssignmentTarget","groupId":"` + dcaTestGroupId + `",` +
		`"deviceAndAppManagementAssignmentFilterId":null,"deviceAndAppManagementAssignmentFilterType":"none"}}`
)

// dcaTestAccessParams returns the AccessParams of the resource with a client that sends its requests to handler.
func dcaTestAccessParams(t *testing.T, handler http.HandlerFunc) *generic.GenericResource {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := msgraph.NewClient(msgraph.VersionBeta)
	client.Endpoint = server.URL
	client.RetryableClient.RetryWaitMin = time.Millisecond
	client.RetryableClient.RetryWaitMax = 2 * time.Millisecond
	template := &DeviceConfigurationAssignmentResource
	r := &generic.GenericResource{
		TypeNameSuffix: template.TypeNameSuffix,
		SpecificSchema: template.SpecificSchema,
		AccessParams: generic.AccessParams{
			BaseUri:        template.AccessParams.BaseUri,
			ParentEntities: template.AccessParams.ParentEntities,
			ReadOptions:    template.AccessParams.ReadOptions,
		},
	}
	r.AccessParams.InitializeGuarded(&client)
	return r
}

// The assignment is read from the filtered collection, as MS Graph has no route for a single assignment. An empty
// collection means that the assignment is gone, an error must not be taken for that.
func TestDeviceConfigurationAssignmentRead(t *testing.T) {
	ctx := context.Background()
	s := DeviceConfigurationAssignmentResource.SpecificSchema
	for _, tc := range []struct {
		name      string
		status    int
		body      string
		wantFound bool
		wantError bool
	}{
		{"found", 200, `{"value":[` + dcaTestItem + `]}`, true, false},
		{"gone", 200, `{"value":[]}`, false, false},
		{"error", 403, `{"error":{"code":"Forbidden","message":"no"}}`, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := dcaTestAccessParams(t, func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodGet || req.URL.Path != dcaTestPath {
					t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
				}
				if got, want := req.URL.Query().Get("$filter"), "id eq '"+dcaTestId+"'"; got != want {
					t.Errorf("$filter = %q, want %q", got, want)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})
			state := tfsdk.State{Schema: s, Raw: depTestValue(t, s, map[string]any{
				"device_configuration_id": dcaTestPolicyId, "id": dcaTestId,
			})}
			resp := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, resp)
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("diagnostics: %v, want error %v", resp.Diagnostics, tc.wantError)
			}
			if found := !resp.State.Raw.IsNull(); found != tc.wantFound {
				t.Fatalf("still in state: %v, want %v", found, tc.wantFound)
			}
			if tc.name != "found" {
				return
			}
			for p, want := range map[*tftypes.AttributePath]string{
				tftypes.NewAttributePath().WithAttributeName("intent"):                                                                    "apply",
				tftypes.NewAttributePath().WithAttributeName("device_configuration_id"):                                                   dcaTestPolicyId,
				tftypes.NewAttributePath().WithAttributeName("target").WithAttributeName("exclusion_group").WithAttributeName("group_id"): dcaTestGroupId,
			} {
				v, _, err := tftypes.WalkAttributePath(resp.State.Raw, p)
				if err != nil {
					t.Fatalf("%s: %v", p, err)
				}
				var got string
				if err := v.(tftypes.Value).As(&got); err != nil || got != want {
					t.Errorf("%s = %q (%v), want %q", p, got, err, want)
				}
			}
		})
	}
}

// A create sends a single POST to the assignments of the policy with intent and target, but without the policy id.
func TestDeviceConfigurationAssignmentCreate(t *testing.T) {
	ctx := context.Background()
	s := DeviceConfigurationAssignmentResource.SpecificSchema
	posts := 0
	r := dcaTestAccessParams(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if req.Method == http.MethodGet {
			_, _ = io.WriteString(w, `{"value":[`+dcaTestItem+`]}`)
			return
		}
		posts++
		if req.Method != http.MethodPost || req.URL.Path != dcaTestPath {
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Errorf("invalid body: %v", err)
		}
		target, _ := body["target"].(map[string]any)
		if body["intent"] != "apply" || target["@odata.type"] != "#microsoft.graph.exclusionGroupAssignmentTarget" || target["groupId"] != dcaTestGroupId {
			t.Errorf("unexpected body: %v", body)
		}
		if _, ok := body["deviceConfigurationId"]; ok {
			t.Errorf("body contains the policy id: %v", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, dcaTestItem)
	})
	plan := depTestValue(t, s, map[string]any{
		"device_configuration_id":         dcaTestPolicyId,
		"intent":                          "apply",
		"target.filter_type":              "none",
		"target.exclusion_group.group_id": dcaTestGroupId,
	})
	resp := &resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
	r.Create(ctx, resource.CreateRequest{Config: tfsdk.Config{Schema: s, Raw: plan}, Plan: tfsdk.Plan{Schema: s, Raw: plan}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %v", resp.Diagnostics)
	}
	if posts != 1 {
		t.Errorf("%d POSTs, want 1", posts)
	}
}

// MS Graph accepts intent "remove" but stores "apply", so it must be rejected at plan time.
func TestDeviceConfigurationAssignmentIntent(t *testing.T) {
	ctx := context.Background()
	attr := DeviceConfigurationAssignmentResource.SpecificSchema.Attributes["intent"].(schema.StringAttribute)
	for value, wantError := range map[string]bool{"apply": false, "remove": true} {
		resp := validator.StringResponse{}
		for _, v := range attr.Validators {
			v.ValidateString(ctx, validator.StringRequest{Path: path.Root("intent"), ConfigValue: types.StringValue(value)}, &resp)
		}
		if resp.Diagnostics.HasError() != wantError {
			t.Errorf("intent %q: diagnostics %v, want error %v", value, resp.Diagnostics, wantError)
		}
	}
}

func TestDeviceConfigurationAssignmentSchema(t *testing.T) {
	resp := resource.SchemaResponse{Diagnostics: diag.Diagnostics{}}
	DeviceConfigurationAssignmentResource.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", resp.Diagnostics)
	}
	if diags := resp.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatalf("invalid schema: %v", diags)
	}
	if _, ok := DeviceConfigurationResource.SpecificSchema.Attributes["intent"]; ok {
		t.Error("intent has been added to the policy resource")
	}
}
