package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTrustedCertificateGroupFromAPIDoesNotAddUnconfiguredRevocationBlock(t *testing.T) {
	ctx := context.Background()
	state := trustedCertificateGroupModel{
		RevocationChecking: types.ListNull(revocationObjectType()),
	}
	diagnostics := diag.Diagnostics{}

	state.fromAPI(ctx, trustedCertificateGroupAPIModel{
		ID:   json.RawMessage(`7`),
		Name: "demo",
		RevocationChecking: &revocationCheckingAPIModel{
			CRLChecking: true,
			OCSP:        true,
		},
	}, &diagnostics)

	if diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diagnostics)
	}
	if !state.RevocationChecking.IsNull() {
		t.Fatalf("API default unexpectedly populated the optional block: %#v", state.RevocationChecking)
	}
}

func TestTrustedCertificateGroupFromAPIRefreshesConfiguredRevocationBlock(t *testing.T) {
	ctx := context.Background()
	configured, diagnostics := types.ListValueFrom(ctx, revocationObjectType(), []revocationCheckingModel{{
		CRLChecking:            types.BoolValue(false),
		OCSP:                   types.BoolValue(false),
		DenyRevocationUnknown:  types.BoolValue(false),
		SupportDisorderedChain: types.BoolValue(false),
		SkipTrustAnchors:       types.BoolValue(false),
	}})
	if diagnostics.HasError() {
		t.Fatalf("could not build configured revocation block: %v", diagnostics)
	}
	state := trustedCertificateGroupModel{RevocationChecking: configured}

	state.fromAPI(ctx, trustedCertificateGroupAPIModel{
		ID:   json.RawMessage(`7`),
		Name: "demo",
		RevocationChecking: &revocationCheckingAPIModel{
			CRLChecking: true,
			OCSP:        true,
		},
	}, &diagnostics)

	if diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diagnostics)
	}
	var values []revocationCheckingModel
	diagnostics.Append(state.RevocationChecking.ElementsAs(ctx, &values, false)...)
	if diagnostics.HasError() {
		t.Fatalf("could not read refreshed revocation block: %v", diagnostics)
	}
	if len(values) != 1 || !values[0].CRLChecking.ValueBool() || !values[0].OCSP.ValueBool() {
		t.Fatalf("configured revocation block was not refreshed from API: %#v", values)
	}
}
