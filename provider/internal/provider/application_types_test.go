package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestPolicyConversionRoundTripsLegacyBlockShape(t *testing.T) {
	ctx := context.Background()
	var diagnostics diag.Diagnostics
	web, diags := types.ListValueFrom(ctx, policyItemObjectType(), []policyItemModel{{Type: types.StringValue("Rule"), ID: types.StringValue("42")}})
	diagnostics.Append(diags...)
	api := types.ListNull(policyItemObjectType())
	container, diags := types.ListValueFrom(ctx, policyContainerObjectType(), []policyContainerModel{{Web: web, API: api}})
	diagnostics.Append(diags...)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}

	converted := policyToAPI(ctx, container, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	if len(converted["Web"]) != 1 || converted["Web"][0].ID != 42 || converted["Web"][0].Type != "Rule" {
		t.Fatalf("unexpected policy API model: %#v", converted)
	}

	roundTrip := policyFromAPI(ctx, converted, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	var containers []policyContainerModel
	diagnostics.Append(roundTrip.ElementsAs(ctx, &containers, false)...)
	var items []policyItemModel
	diagnostics.Append(containers[0].Web.ElementsAs(ctx, &items, false)...)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	if len(items) != 1 || items[0].ID.ValueString() != "42" || items[0].Type.ValueString() != "Rule" {
		t.Fatalf("unexpected Terraform policy model: %#v", items)
	}
}

func TestPolicyFromAPIForStatePreservesOmittedPolicyForEmptyResponse(t *testing.T) {
	ctx := context.Background()
	empty := types.ListNull(policyContainerObjectType())
	response := map[string][]policyItemAPIModel{"Web": {}, "API": {}}
	var diagnostics diag.Diagnostics

	state := policyFromAPIForState(ctx, empty, response, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	if !state.IsNull() {
		t.Fatalf("expected omitted policy to remain null, got %#v", state)
	}
}

func TestPolicyFromAPIForStateKeepsConfiguredBlockShapeWhenResponseIsEmpty(t *testing.T) {
	ctx := context.Background()
	emptyPolicy := types.ListNull(policyItemObjectType())
	configured, diags := types.ListValueFrom(ctx, policyContainerObjectType(), []policyContainerModel{{Web: emptyPolicy, API: emptyPolicy}})
	if diags.HasError() {
		t.Fatal(diags.Errors())
	}
	var diagnostics diag.Diagnostics
	state := policyFromAPIForState(ctx, configured, nil, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	if state.IsNull() || len(state.Elements()) != 1 {
		t.Fatalf("expected configured empty policy block to remain present, got %#v", state)
	}
}

func TestApplicationDpopAndExtendedPropertiesRoundTrip(t *testing.T) {
	ctx := context.Background()
	dpop := applicationDpopSettingsModel{
		OverrideDpopSettings: types.BoolValue(true),
		DpopType:             types.StringValue("REQUIRED"),
		NonceRequired:        types.BoolValue(true),
		DpopProofLifetime:    types.Int64Value(240),
	}
	dpopValue, diags := types.ObjectValueFrom(ctx, applicationDpopSettingsAttrTypes(), dpop)
	if diags.HasError() {
		t.Fatal(diags.Errors())
	}
	propertyValues, diags := types.ListValueFrom(ctx, types.StringType, []string{"blue", "green"})
	if diags.HasError() {
		t.Fatal(diags.Errors())
	}
	extendedProperties, diags := types.MapValueFrom(ctx, types.ObjectType{AttrTypes: applicationExtendedPropertyAttrTypes()}, map[string]applicationExtendedPropertyModel{
		"environment": {Values: propertyValues},
	})
	if diags.HasError() {
		t.Fatal(diags.Errors())
	}

	model := applicationModel{
		ApplicationType:                 types.StringValue("API"),
		AuthenticationChallengePolicyID: types.StringValue("0"),
		ContextRoot:                     types.StringValue("/example"),
		Destination:                     types.StringValue("https://backend.example.test"),
		DpopSettings:                    dpopValue,
		ExtendedProperties:              extendedProperties,
		Name:                            types.StringValue("example"),
		Policy:                          types.ListNull(policyContainerObjectType()),
		SidebandClientID:                types.StringValue(""),
		SiteID:                          types.StringValue("1"),
		VirtualHostIDs:                  types.SetNull(types.StringType),
		WebSessionID:                    types.StringValue("2"),
	}
	var diagnostics diag.Diagnostics
	api := model.toAPI(ctx, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	payload, err := json.Marshal(api)
	if err != nil {
		t.Fatal(err)
	}
	var encoded map[string]json.RawMessage
	if err := json.Unmarshal(payload, &encoded); err != nil {
		t.Fatal(err)
	}
	var encodedDpop applicationDpopSettingsAPIModel
	if err := json.Unmarshal(encoded["dpopSettings"], &encodedDpop); err != nil {
		t.Fatalf("decode dpopSettings from %s: %v", payload, err)
	}
	if !encodedDpop.OverrideDpopSettings || encodedDpop.DpopType != "REQUIRED" || !encodedDpop.NonceRequired || encodedDpop.DpopProofLifetime != 240 {
		t.Fatalf("unexpected DPoP settings: %#v", encodedDpop)
	}
	var encodedProperties map[string]applicationExtendedPropertyAPIModel
	if err := json.Unmarshal(encoded["extendedProperties"], &encodedProperties); err != nil {
		t.Fatalf("decode extendedProperties from %s: %v", payload, err)
	}
	if got := encodedProperties["environment"].Values; len(got) != 2 || got[0] != "blue" || got[1] != "green" {
		t.Fatalf("unexpected extended property values: %#v", got)
	}

	var roundTrip applicationModel
	roundTrip.fromAPI(ctx, api, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	converted := roundTrip.toAPI(ctx, &diagnostics)
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	if converted.DpopSettings == nil || *converted.DpopSettings != *api.DpopSettings {
		t.Fatalf("DPoP settings round trip mismatch: got %#v, want %#v", converted.DpopSettings, api.DpopSettings)
	}
	if got := converted.ExtendedProperties["environment"].Values; len(got) != 2 || got[0] != "blue" || got[1] != "green" {
		t.Fatalf("extended properties round trip mismatch: %#v", got)
	}
}

func TestApplicationOmitsUnsetDpopAndExtendedProperties(t *testing.T) {
	ctx := context.Background()
	model := applicationModel{
		AuthenticationChallengePolicyID: types.StringValue("0"),
		ContextRoot:                     types.StringValue("/example"),
		Destination:                     types.StringValue("https://backend.example.test"),
		DpopSettings:                    types.ObjectNull(applicationDpopSettingsAttrTypes()),
		ExtendedProperties:              types.MapNull(types.ObjectType{AttrTypes: applicationExtendedPropertyAttrTypes()}),
		Policy:                          types.ListNull(policyContainerObjectType()),
		SidebandClientID:                types.StringValue(""),
		SiteID:                          types.StringValue("1"),
		VirtualHostIDs:                  types.SetNull(types.StringType),
		WebSessionID:                    types.StringValue("2"),
	}
	var diagnostics diag.Diagnostics
	payload, err := json.Marshal(model.toAPI(ctx, &diagnostics))
	if err != nil {
		t.Fatal(err)
	}
	if diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
	var encoded map[string]json.RawMessage
	if err := json.Unmarshal(payload, &encoded); err != nil {
		t.Fatal(err)
	}
	if _, exists := encoded["dpopSettings"]; exists {
		t.Fatalf("unset dpop_settings should be omitted, got %s", payload)
	}
	if _, exists := encoded["extendedProperties"]; exists {
		t.Fatalf("unset extended_properties should be omitted, got %s", payload)
	}
}

func TestApplicationSchemaIsValid(t *testing.T) {
	ctx := context.Background()
	var response resource.SchemaResponse
	(&applicationResource{}).Schema(ctx, resource.SchemaRequest{}, &response)
	if diagnostics := response.Schema.ValidateImplementation(ctx); diagnostics.HasError() {
		t.Fatal(diagnostics.Errors())
	}
}
