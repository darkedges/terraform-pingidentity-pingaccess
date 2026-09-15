package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAuthnReqListModelRoundTrip(t *testing.T) {
	items, diags := types.ListValueFrom(context.Background(), types.StringType, []string{"urn:example:pwd", "urn:example:mfa"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	model := authnReqListModel{Name: types.StringValue("login"), AuthnReqs: items}
	var diagnostics diag.Diagnostics
	api := model.toAPI(context.Background(), &diagnostics)
	if diagnostics.HasError() || len(api.AuthnReqs) != 2 || api.AuthnReqs[1] != "urn:example:mfa" {
		t.Fatalf("unexpected API model: %#v (%v)", api, diagnostics)
	}
	var restored authnReqListModel
	restored.fromAPI(context.Background(), authnReqListAPIModel{ID: []byte("31"), Name: api.Name, AuthnReqs: api.AuthnReqs}, &diagnostics)
	if diagnostics.HasError() || restored.ID.ValueString() != "31" || restored.Name.ValueString() != model.Name.ValueString() {
		t.Fatalf("unexpected restored model: %#v (%v)", restored, diagnostics)
	}
}
