package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRuleFromAPIPreservesConfiguredConfiguration(t *testing.T) {
	configured := `{"cidrNotation":"10.0.0.0/8"}`
	state := ruleModel{Configuration: types.StringValue(configured)}
	diagnostics := diag.Diagnostics{}
	state.fromAPI(context.Background(), ruleAPIModel{
		ID: json.RawMessage(`12`), ClassName: "com.example.Rule", Name: "rule",
		Configuration: map[string]any{"cidrNotation": "10.0.0.0/8", "negate": false},
	}, &diagnostics)

	if diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diagnostics)
	}
	if state.Configuration.ValueString() != configured {
		t.Fatalf("configuration changed unexpectedly: %s", state.Configuration.ValueString())
	}
}

func TestRuleFromAPIHydratesImportedConfiguration(t *testing.T) {
	state := ruleModel{}
	diagnostics := diag.Diagnostics{}
	state.fromAPI(context.Background(), ruleAPIModel{
		ID: json.RawMessage(`12`), ClassName: "com.example.Rule", Name: "rule",
		Configuration: map[string]any{"negate": false},
	}, &diagnostics)

	if diagnostics.HasError() || state.Configuration.ValueString() != `{"negate":false}` {
		t.Fatalf("unexpected imported state: diagnostics=%v configuration=%q", diagnostics, state.Configuration.ValueString())
	}
}
