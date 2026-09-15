package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAcmeServerModelRoundTrip(t *testing.T) {
	model := acmeServerModel{Name: types.StringValue("ca"), URL: types.StringValue("https://ca.example"), AcmeAccounts: types.StringValue(`[]`)}
	var d diag.Diagnostics
	api := model.toAPI(&d)
	if d.HasError() || api.Name != "ca" {
		t.Fatalf("unexpected API: %#v (%v)", api, d)
	}
	var restored acmeServerModel
	restored.fromAPI(acmeServerAPIModel{ID: []byte(`"acme-1"`), Name: api.Name, URL: api.URL, AcmeAccounts: api.AcmeAccounts}, &d)
	if d.HasError() || restored.ID.ValueString() != "acme-1" {
		t.Fatalf("unexpected state: %#v (%v)", restored, d)
	}
}

func TestAdminReplicaModelRoundTrip(t *testing.T) {
	model := adminReplicaModel{Name: types.StringValue("replica"), HostPort: types.StringValue("pa.example:3030"), Keys: types.StringValue(`[]`), CertificateHash: types.StringValue(`{"algorithm":"SHA256","hexValue":"abc"}`)}
	var d diag.Diagnostics
	api := model.toAPI(&d)
	if d.HasError() || api.HostPort != "pa.example:3030" {
		t.Fatalf("unexpected API: %#v (%v)", api, d)
	}
}

func TestHSMProviderModelRoundTrip(t *testing.T) {
	model := hsmProviderModel{ClassName: types.StringValue("com.example.HSM"), Name: types.StringValue("hsm"), Configuration: types.StringValue(`{"slot":1}`)}
	var d diag.Diagnostics
	api := model.toAPI(&d)
	if d.HasError() || api.Configuration["slot"] != float64(1) {
		t.Fatalf("unexpected API: %#v (%v)", api, d)
	}
}

func TestPingOneConnectionModelRoundTrip(t *testing.T) {
	protocols, _ := types.ListValueFrom(context.Background(), types.StringType, []string{"TLSv1.3"})
	ciphers, _ := types.ListValueFrom(context.Background(), types.StringType, []string{"TLS_AES_256_GCM_SHA384"})
	model := pingOneConnectionModel{Name: types.StringValue("pingone"), Credential: types.StringValue("secret"), SSLProtocols: protocols, SSLCiphers: ciphers}
	var d diag.Diagnostics
	api := model.toAPI(context.Background(), &d)
	if d.HasError() || api.Credential == nil || len(api.SSLProtocols) != 1 {
		t.Fatalf("unexpected API: %#v (%v)", api, d)
	}
}

func TestLicenseModelRoundTrip(t *testing.T) {
	model := licenseModel{Name: types.StringValue("license"), ID: types.StringValue("1"), Product: types.StringValue("PingAccess"), Version: types.StringValue("9.1"), Organization: types.StringValue("Example"), Tier: types.StringValue("Enterprise"), ExpirationDate: types.StringValue("2030-01-01"), IssueDate: types.StringValue("2026-01-01"), EnforcementType: types.Int64Value(1), MaxApplications: types.Int64Value(100)}
	api := model.toAPI()
	var restored licenseModel
	restored.fromAPI(api)
	if restored.ID.ValueString() != "0" || restored.Product.ValueString() != "PingAccess" {
		t.Fatalf("unexpected license state: %#v", restored)
	}
}
