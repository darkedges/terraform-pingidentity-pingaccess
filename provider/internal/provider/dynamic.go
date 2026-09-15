package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func dynamicObjectToGo(ctx context.Context, value types.Dynamic) (map[string]any, error) {
	if value.IsNull() || value.IsUnknown() || value.UnderlyingValue() == nil {
		return nil, fmt.Errorf("configuration must be known and non-null")
	}
	if stringValue, ok := value.UnderlyingValue().(types.String); ok {
		var result map[string]any
		if err := json.Unmarshal([]byte(stringValue.ValueString()), &result); err != nil {
			return nil, fmt.Errorf("configuration string must contain a JSON object: %w", err)
		}
		return result, nil
	}
	terraformValue, err := value.UnderlyingValue().ToTerraformValue(ctx)
	if err != nil {
		return nil, fmt.Errorf("convert configuration to Terraform value: %w", err)
	}
	converted, err := terraformValueToGo(terraformValue)
	if err != nil {
		return nil, err
	}
	result, ok := converted.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("configuration must be an object or a JSON object string, got %T", converted)
	}
	return result, nil
}

func terraformValueToGo(value tftypes.Value) (any, error) {
	if !value.IsKnown() {
		return nil, fmt.Errorf("configuration contains an unknown value")
	}
	if value.IsNull() {
		return nil, nil
	}
	typeOf := value.Type()
	switch {
	case typeOf.Is(tftypes.String):
		var result string
		return result, value.As(&result)
	case typeOf.Is(tftypes.Bool):
		var result bool
		return result, value.As(&result)
	case typeOf.Is(tftypes.Number):
		result := big.NewFloat(0)
		if err := value.As(result); err != nil {
			return nil, err
		}
		if integer, accuracy := result.Int64(); accuracy == big.Exact {
			return integer, nil
		}
		floating, _ := result.Float64()
		return floating, nil
	}
	if _, ok := typeOf.(tftypes.Object); ok {
		return terraformObjectToGo(value)
	}
	if _, ok := typeOf.(tftypes.Map); ok {
		return terraformObjectToGo(value)
	}
	if _, ok := typeOf.(tftypes.List); ok {
		return terraformSequenceToGo(value)
	}
	if _, ok := typeOf.(tftypes.Set); ok {
		return terraformSequenceToGo(value)
	}
	if _, ok := typeOf.(tftypes.Tuple); ok {
		return terraformSequenceToGo(value)
	}
	return nil, fmt.Errorf("unsupported dynamic configuration type %s", typeOf)
}

func terraformObjectToGo(value tftypes.Value) (map[string]any, error) {
	var attributes map[string]tftypes.Value
	if err := value.As(&attributes); err != nil {
		return nil, err
	}
	result := make(map[string]any, len(attributes))
	for name, attribute := range attributes {
		converted, err := terraformValueToGo(attribute)
		if err != nil {
			return nil, fmt.Errorf("convert configuration.%s: %w", name, err)
		}
		result[name] = converted
	}
	return result, nil
}

func terraformSequenceToGo(value tftypes.Value) ([]any, error) {
	var elements []tftypes.Value
	if err := value.As(&elements); err != nil {
		return nil, err
	}
	result := make([]any, 0, len(elements))
	for index, element := range elements {
		converted, err := terraformValueToGo(element)
		if err != nil {
			return nil, fmt.Errorf("convert configuration element %d: %w", index, err)
		}
		result = append(result, converted)
	}
	return result, nil
}

func dynamicJSONValue(value map[string]any) (types.Dynamic, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return types.DynamicNull(), err
	}
	return types.DynamicValue(types.StringValue(string(encoded))), nil
}
