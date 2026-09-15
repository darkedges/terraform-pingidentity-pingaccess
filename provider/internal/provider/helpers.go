package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

func apiID(raw json.RawMessage) string {
	return strings.Trim(string(raw), "\"")
}

// rawString converts an API scalar that may be encoded as either a JSON string
// or a JSON number into the string representation used by Terraform state.
func rawString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return value
	}
	return strings.TrimSpace(string(raw))
}

func setStringSet(ctx context.Context, values []string, target *types.Set, diagnostics *diag.Diagnostics) {
	value, diags := types.SetValueFrom(ctx, types.StringType, values)
	diagnostics.Append(diags...)
	if !diagnostics.HasError() {
		*target = value
	}
}

func setInt64Set(ctx context.Context, values []int64, target *types.Set, diagnostics *diag.Diagnostics) {
	value, diags := types.SetValueFrom(ctx, types.Int64Type, values)
	diagnostics.Append(diags...)
	if !diagnostics.HasError() {
		*target = value
	}
}

func readNotFound(resourceName string, err error, remove func()) diag.Diagnostics {
	if client.IsNotFound(err) {
		remove()
		return nil
	}
	return diag.Diagnostics{diag.NewErrorDiagnostic("Unable to read "+resourceName, err.Error())}
}

func operationError(operation, resourceName string, err error) diag.Diagnostics {
	return diag.Diagnostics{diag.NewErrorDiagnostic(fmt.Sprintf("Unable to %s %s", operation, resourceName), err.Error())}
}
