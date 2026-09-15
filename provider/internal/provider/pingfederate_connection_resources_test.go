package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

func TestPingFederateAdminReadReconcilesDefaultsAndPreservesOAuthConfig(t *testing.T) {
	configuredOAuthConfig := `{"clientId":"demo","clientSecret":"configured-secret"}`
	model := pingFederateAdminModel{
		OAuthAuthenticationConfig: types.StringValue(configuredOAuthConfig),
		ExpectedHostname:          types.StringNull(),
		AuditLevel:                types.StringNull(),
		BasePath:                  types.StringNull(),
		UseProxy:                  types.BoolNull(),
	}
	model.fromAPI(map[string]any{
		"expectedHostname": "",
		"auditLevel":       "OFF",
		"basePath":         "",
		"useProxy":         false,
		"oAuthAuthenticationConfig": map[string]any{
			"clientId":     "demo",
			"clientSecret": "",
		},
	})

	if got := model.OAuthAuthenticationConfig.ValueString(); got != configuredOAuthConfig {
		t.Fatalf("OAuth config was overwritten by the API's masked response: got %q", got)
	}
	if model.ExpectedHostname.ValueString() != "" || model.AuditLevel.ValueString() != "OFF" || model.BasePath.ValueString() != "" || model.UseProxy.ValueBool() {
		t.Fatalf("API defaults were not reconciled into state: %#v", model)
	}
}

func TestPingFederateAdminReadHydratesComputedOAuthConfig(t *testing.T) {
	model := pingFederateAdminModel{OAuthAuthenticationConfig: types.StringUnknown()}
	model.fromAPI(map[string]any{
		"oAuthAuthenticationConfig": map[string]any{"clientId": "demo"},
	})
	if got := model.OAuthAuthenticationConfig.ValueString(); got != `{"clientId":"demo"}` {
		t.Fatalf("OAuth config was not hydrated from API response: got %q", got)
	}
}

func TestPingFederateRuntimeWriteIncludesIssuer(t *testing.T) {
	const issuer = "https://pf.example.test:9031"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		t.Helper()
		if req.Method != http.MethodPut || req.URL.Path != "/pa-admin-api/v3/pingfederate/runtime" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		if got, _ := body["issuer"].(string); got != issuer {
			t.Errorf("request issuer = %q, want %q", got, issuer)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                    issuer,
			"host":                      "pf.example.test",
			"port":                      9031,
			"secure":                    true,
			"privateKeyJwtAudienceType": "AUDIENCE",
		})
	}))
	defer server.Close()

	paClient, err := client.New(client.Config{BaseURL: server.URL, ContextPath: "/pa-admin-api/v3"})
	if err != nil {
		t.Fatalf("create PingAccess client: %v", err)
	}
	resource := pingFederateRuntimeResource{client: paClient}
	model := pingFederateRuntimeModel{
		Issuer:                    types.StringValue(issuer),
		Host:                      types.StringValue("pf.example.test"),
		Port:                      types.Int64Value(9031),
		Secure:                    types.BoolValue(true),
		PrivateKeyJWTAudienceType: types.StringValue("AUDIENCE"),
		TrustedCertificateGroupID: types.Int64Value(1),
	}
	var diagnostics diag.Diagnostics
	resource.write(context.Background(), &model, &diagnostics)
	if diagnostics.HasError() {
		t.Fatalf("runtime update returned diagnostics: %v", diagnostics)
	}
	if model.Issuer.ValueString() != issuer {
		t.Fatalf("runtime issuer state = %q, want %q", model.Issuer.ValueString(), issuer)
	}
}

func TestPingFederateRuntimeWriteResolvesOptionalUnknownsOmittedByAPI(t *testing.T) {
	const issuer = "https://pf.example.test:9031"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPut || req.URL.Path != "/pa-admin-api/v3/pingfederate/runtime" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                    issuer,
			"host":                      "pf.example.test",
			"port":                      9031,
			"secure":                    true,
			"backChannelSecure":         true,
			"skipHostnameVerification":  true,
			"privateKeyJwtAudienceType": "AUDIENCE",
		})
	}))
	defer server.Close()

	paClient, err := client.New(client.Config{BaseURL: server.URL, ContextPath: "/pa-admin-api/v3"})
	if err != nil {
		t.Fatalf("create PingAccess client: %v", err)
	}
	resource := pingFederateRuntimeResource{client: paClient}
	model := pingFederateRuntimeModel{
		Issuer:                    types.StringValue(issuer),
		Host:                      types.StringValue("pf.example.test"),
		Port:                      types.Int64Value(9031),
		Secure:                    types.BoolUnknown(),
		Targets:                   types.ListUnknown(types.StringType),
		SkipHostnameVerification:  types.BoolUnknown(),
		ExpectedHostname:          types.StringUnknown(),
		BackChannelBasePath:       types.StringUnknown(),
		BackChannelSecure:         types.BoolUnknown(),
		UseSLO:                    types.BoolUnknown(),
		PrivateKeyJWTAudienceType: types.StringUnknown(),
		Application:               types.StringUnknown(),
		AvailabilityProfileID:     types.Int64Unknown(),
		LoadBalancingStrategyID:   types.Int64Unknown(),
		AuditLevel:                types.StringUnknown(),
		TrustedCertificateGroupID: types.Int64Unknown(),
		UseProxy:                  types.BoolUnknown(),
		BasePath:                  types.StringUnknown(),
	}
	var diagnostics diag.Diagnostics
	resource.write(context.Background(), &model, &diagnostics)
	if diagnostics.HasError() {
		t.Fatalf("runtime update returned diagnostics: %v", diagnostics)
	}

	if model.Secure.IsUnknown() || model.Targets.IsUnknown() || model.Application.IsUnknown() ||
		model.AuditLevel.IsUnknown() || model.AvailabilityProfileID.IsUnknown() ||
		model.BackChannelBasePath.IsUnknown() || model.BasePath.IsUnknown() ||
		model.ExpectedHostname.IsUnknown() || model.LoadBalancingStrategyID.IsUnknown() {
		t.Fatalf("runtime apply result still contains unknown values: %#v", model)
	}
	if !model.Application.IsNull() || !model.AuditLevel.IsNull() || !model.AvailabilityProfileID.IsNull() ||
		!model.BackChannelBasePath.IsNull() || !model.BasePath.IsNull() || !model.ExpectedHostname.IsNull() ||
		!model.LoadBalancingStrategyID.IsNull() || !model.Targets.IsNull() {
		t.Fatalf("omitted API fields should be represented as null: %#v", model)
	}
}
