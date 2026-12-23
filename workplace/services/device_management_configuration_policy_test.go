package services

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"terraform-provider-microsoft365wp/workplace/external/msgraph"
	"terraform-provider-microsoft365wp/workplace/generic"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// TestDeviceManagementConfigurationPolicyUnassignBeforeDelete checks that the assignments get removed before a policy
// gets deleted (#249: otherwise the hidden ADMX shadow groupPolicyConfiguration keeps them, incl. assignment filters).
func TestDeviceManagementConfigurationPolicyUnassignBeforeDelete(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, _ := io.ReadAll(req.Body)
		requests = append(requests, req.Method+" "+req.URL.Path+" "+string(b))
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	client := msgraph.NewClient(msgraph.VersionBeta)
	client.Endpoint = server.URL
	client.RetryableClient.RetryWaitMin = time.Millisecond
	client.RetryableClient.RetryWaitMax = 2 * time.Millisecond
	r := &generic.GenericResource{AccessParams: generic.AccessParams{BaseUri: DeviceManagementConfigurationPolicyResource.AccessParams.BaseUri}}
	r.AccessParams.InitializeGuarded(&client)

	found := false
	for _, a := range DeviceManagementConfigurationPolicyResource.AccessParams.WriteOptions.SubActions {
		a.Initialize()
		if !a.CheckRunAction(generic.OperationDelete) {
			continue
		}
		found = true
		diags := diag.Diagnostics{}
		a.ExecutePre(context.Background(), &diags, &generic.WriteSubActionRequest{GenRes: r, Operation: generic.OperationDelete, Id: "p1", SubActionsData: map[string]any{}})
		if diags.HasError() {
			t.Fatal(diags)
		}
	}
	if !found {
		t.Fatal("no sub-action runs on delete")
	}
	want := `POST /beta/deviceManagement/configurationPolicies/p1/assign {"assignments":[]}`
	if len(requests) != 1 || requests[0] != want {
		t.Errorf("requests before the delete: got %q, want [%q]", requests, want)
	}
}
