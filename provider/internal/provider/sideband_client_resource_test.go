package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSidebandClientModelRoundTrip(t *testing.T) {
	model := sidebandClientModel{
		Name:              types.StringValue("sideband"),
		Description:       types.StringValue("client"),
		ClientCredentials: types.StringValue(`[{"credentialsType":"SECRET","sharedSecretConfig":{"secret":{"value":"token"}}}]`),
	}
	var diagnostics diag.Diagnostics
	api := model.toAPI(&diagnostics)
	if diagnostics.HasError() || len(api.ClientCredentials) == 0 {
		t.Fatalf("unexpected conversion: %#v (%v)", api, diagnostics)
	}
	var restored sidebandClientModel
	restored.fromAPI(sidebandClientAPIModel{ID: []byte("21"), Name: api.Name, Description: api.Description, ClientCredentials: api.ClientCredentials}, &diagnostics)
	if diagnostics.HasError() || restored.ID.ValueString() != "21" || restored.ClientCredentials.ValueString() != model.ClientCredentials.ValueString() {
		t.Fatalf("unexpected restored model: %#v (%v)", restored, diagnostics)
	}
}
