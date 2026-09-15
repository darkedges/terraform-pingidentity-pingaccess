package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestEngineModelRoundTrip(t *testing.T) {
	model := engineModel{Name: types.StringValue("engine"), Description: types.StringValue("node"), Keys: types.StringValue(`[{"jwk":{"kty":"RSA"}}]`), CertificateHash: types.StringValue(`{"algorithm":"SHA256","hexValue":"abc"}`)}
	var diagnostics diag.Diagnostics
	api := model.toAPI(&diagnostics)
	if diagnostics.HasError() || len(api.Keys) == 0 || len(api.CertificateHash) == 0 {
		t.Fatalf("unexpected API model: %#v (%v)", api, diagnostics)
	}
	var restored engineModel
	restored.fromAPI(engineAPIModel{ID: []byte("41"), Name: api.Name, Description: api.Description, Keys: api.Keys, CertificateHash: api.CertificateHash}, &diagnostics)
	if diagnostics.HasError() || restored.ID.ValueString() != "41" || restored.Keys.ValueString() != model.Keys.ValueString() {
		t.Fatalf("unexpected restored model: %#v (%v)", restored, diagnostics)
	}
}
