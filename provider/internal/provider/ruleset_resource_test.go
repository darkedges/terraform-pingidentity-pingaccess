package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRulesetModelRoundTrip(t *testing.T) {
	policy, diags := types.ListValueFrom(context.Background(), types.Int64Type, []int64{4, 8})
	if diags.HasError() {
		t.Fatal(diags)
	}
	model := rulesetModel{Name: types.StringValue("all-of"), SuccessCriteria: types.StringValue("SuccessIfAllSucceed"), ElementType: types.StringValue("Rule"), Policy: policy}
	var diagnostics diag.Diagnostics
	api := model.toAPI(context.Background(), &diagnostics)
	if diagnostics.HasError() || len(api.Policy) != 2 || api.Policy[1] != 8 {
		t.Fatalf("unexpected API model: %#v (%v)", api, diagnostics)
	}
	var restored rulesetModel
	restored.fromAPI(context.Background(), rulesetAPIModel{ID: []byte("11"), Name: api.Name, SuccessCriteria: api.SuccessCriteria, ElementType: api.ElementType, Policy: api.Policy}, &diagnostics)
	if diagnostics.HasError() || restored.ID.ValueString() != "11" || restored.SuccessCriteria.ValueString() != model.SuccessCriteria.ValueString() {
		t.Fatalf("unexpected restored model: %#v (%v)", restored, diagnostics)
	}
}
