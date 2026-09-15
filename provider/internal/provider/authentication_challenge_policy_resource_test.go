package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAuthenticationChallengePolicyModelRoundTrip(t *testing.T) {
	model := authenticationChallengePolicyModel{
		Name:                     types.StringValue("browser-challenges"),
		Description:              types.StringValue("challenge policy"),
		ChallengeResponseChain:   types.StringValue(`[{"requestMatcher":{"className":"com.example.Matcher"},"challengeResponse":{"generator":{"className":"com.example.Generator","configuration":{}}}}]`),
		DefaultChallengeResponse: types.StringValue(`{"generator":{"className":"com.example.Generator","configuration":{}}}`),
	}
	var diagnostics diag.Diagnostics
	api := model.toAPI(&diagnostics)
	if diagnostics.HasError() || len(api.ChallengeResponseChain) == 0 || len(api.DefaultChallengeResponse) == 0 {
		t.Fatalf("unexpected conversion: %#v (%v)", api, diagnostics)
	}
	var restored authenticationChallengePolicyModel
	restored.fromAPI(authenticationChallengePolicyAPIModel{ID: []byte(`"policy-1"`), Name: api.Name, Description: api.Description, ChallengeResponseChain: api.ChallengeResponseChain, DefaultChallengeResponse: api.DefaultChallengeResponse}, &diagnostics)
	if diagnostics.HasError() || restored.ID.ValueString() != "policy-1" || restored.Name.ValueString() != model.Name.ValueString() {
		t.Fatalf("unexpected restored model: %#v (%v)", restored, diagnostics)
	}
}

func TestAuthenticationChallengePolicyRequiresJSONPayloads(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := authenticationChallengePolicyModel{Name: types.StringValue("policy")}
	_ = model.toAPI(&diagnostics)
	if !diagnostics.HasError() {
		t.Fatal("expected missing JSON diagnostics")
	}
}
