package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDynamicObjectToGoSupportsObjectAndLegacyJSONString(t *testing.T) {
	object := types.DynamicValue(types.ObjectValueMust(
		map[string]attr.Type{"path": types.StringType, "enabled": types.BoolType, "ports": types.TupleType{ElemTypes: []attr.Type{types.Int64Type, types.Int64Type}}},
		map[string]attr.Value{"path": types.StringValue("/bar"), "enabled": types.BoolValue(true), "ports": types.TupleValueMust([]attr.Type{types.Int64Type, types.Int64Type}, []attr.Value{types.Int64Value(443), types.Int64Value(8443)})},
	))
	result, err := dynamicObjectToGo(context.Background(), object)
	if err != nil {
		t.Fatal(err)
	}
	if result["path"] != "/bar" || result["enabled"] != true || len(result["ports"].([]any)) != 2 {
		t.Fatalf("unexpected object conversion: %#v", result)
	}

	legacy := types.DynamicValue(types.StringValue(`{"path":"/legacy"}`))
	result, err = dynamicObjectToGo(context.Background(), legacy)
	if err != nil {
		t.Fatal(err)
	}
	if result["path"] != "/legacy" {
		t.Fatalf("unexpected legacy conversion: %#v", result)
	}
}
