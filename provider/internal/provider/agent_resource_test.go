package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAgentModelRoundTripPreservesAPIFields(t *testing.T) {
	ctx := context.Background()
	shared, diags := types.SetValueFrom(ctx, types.Int64Type, []int64{7, 9})
	if diags.HasError() {
		t.Fatal(diags)
	}
	failover, diags := types.ListValueFrom(ctx, types.StringType, []string{"pa-2.example:3030", "pa-3.example:3030"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	model := agentModel{
		Name: types.StringValue("edge-agent"), Hostname: types.StringValue("agent.example"), Port: types.Int64Value(3030),
		SharedSecretIDs: shared, FailoverHosts: failover, IPSource: types.StringValue(`{"headerNameList":["X-Forwarded-For"],"listValueLocation":"FIRST"}`),
		Keys: types.StringValue(`[{"jwk":{"kty":"RSA"}}]`), CertificateHash: types.StringValue(`{"algorithm":"SHA256","hexValue":"abc"}`),
	}
	var diagnostics diag.Diagnostics
	api := model.toAPI(ctx, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if api.Name != "edge-agent" || len(api.SharedSecretIDs) != 2 || len(api.FailoverHosts) != 2 {
		t.Fatalf("unexpected API model: %#v", api)
	}
	if string(api.IPSource) != `{"headerNameList":["X-Forwarded-For"],"listValueLocation":"FIRST"}` {
		t.Fatalf("unexpected ip source: %s", api.IPSource)
	}

	restored := model
	restored.fromAPI(ctx, agentAPIModel{ID: []byte("12"), Name: api.Name, Hostname: api.Hostname, Port: api.Port, SharedSecretIDs: api.SharedSecretIDs, FailoverHosts: api.FailoverHosts, IPSource: api.IPSource, Keys: api.Keys, CertificateHash: api.CertificateHash}, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	if restored.ID.ValueString() != "12" || restored.IPSource.ValueString() != model.IPSource.ValueString() || restored.Keys.ValueString() != model.Keys.ValueString() {
		t.Fatalf("unexpected restored model: %#v", restored)
	}
}

func TestAgentModelRejectsInvalidJSON(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := agentModel{Name: types.StringValue("agent"), Hostname: types.StringValue("host"), Port: types.Int64Value(3030), IPSource: types.StringValue("not-json")}
	_ = model.toAPI(context.Background(), &diagnostics)
	if !diagnostics.HasError() {
		t.Fatal("expected invalid JSON diagnostic")
	}
}
