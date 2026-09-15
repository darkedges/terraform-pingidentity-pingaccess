package provider

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type policyItemModel struct {
	Type types.String `tfsdk:"type"`
	ID   types.String `tfsdk:"id"`
}

type policyContainerModel struct {
	Web types.List `tfsdk:"web"`
	API types.List `tfsdk:"api"`
}

type policyItemAPIModel struct {
	Type string `json:"type"`
	ID   int64  `json:"id"`
}

func policyBlock() schema.ListNestedBlock {
	item := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"type": schema.StringAttribute{Required: true},
		"id":   schema.StringAttribute{Required: true},
	}}}
	return schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Blocks: map[string]schema.Block{"web": item, "api": item}}}
}

func policyItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{"type": types.StringType, "id": types.StringType}}
}

func policyContainerObjectType() types.ObjectType {
	itemList := types.ListType{ElemType: policyItemObjectType()}
	return types.ObjectType{AttrTypes: map[string]attr.Type{"web": itemList, "api": itemList}}
}

func policyToAPI(ctx context.Context, value types.List, diagnostics *diag.Diagnostics) map[string][]policyItemAPIModel {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	var containers []policyContainerModel
	diagnostics.Append(value.ElementsAs(ctx, &containers, false)...)
	if diagnostics.HasError() || len(containers) == 0 {
		return nil
	}
	result := map[string][]policyItemAPIModel{}
	for key, configured := range map[string]types.List{"Web": containers[0].Web, "API": containers[0].API} {
		if configured.IsNull() || configured.IsUnknown() {
			continue
		}
		var items []policyItemModel
		diagnostics.Append(configured.ElementsAs(ctx, &items, false)...)
		for _, item := range items {
			id, err := strconv.ParseInt(item.ID.ValueString(), 10, 64)
			if err != nil {
				diagnostics.AddError("Invalid policy item ID", "Policy IDs must be decimal integers: "+err.Error())
				continue
			}
			result[key] = append(result[key], policyItemAPIModel{Type: item.Type.ValueString(), ID: id})
		}
	}
	return result
}

func policyFromAPI(ctx context.Context, input map[string][]policyItemAPIModel, diagnostics *diag.Diagnostics) types.List {
	if input == nil {
		return types.ListNull(policyContainerObjectType())
	}
	container := policyContainerModel{Web: policyItemsFromAPI(ctx, input["Web"], diagnostics), API: policyItemsFromAPI(ctx, input["API"], diagnostics)}
	result, diags := types.ListValueFrom(ctx, policyContainerObjectType(), []policyContainerModel{container})
	diagnostics.Append(diags...)
	return result
}

// policyFromAPIForState keeps an omitted policy block omitted when PingAccess
// returns an empty/default policy map. When policies were configured, an empty
// response is still represented as an empty policy container so Terraform can
// detect that the configured assignments are missing remotely.
func policyFromAPIForState(ctx context.Context, configured types.List, input map[string][]policyItemAPIModel, diagnostics *diag.Diagnostics) types.List {
	if !policyAPIHasItems(input) && !policyListHasItems(ctx, configured, diagnostics) {
		return configured
	}
	if input == nil {
		input = map[string][]policyItemAPIModel{}
	}
	return policyFromAPI(ctx, input, diagnostics)
}

func policyAPIHasItems(input map[string][]policyItemAPIModel) bool {
	for _, items := range input {
		if len(items) > 0 {
			return true
		}
	}
	return false
}

func policyListHasItems(ctx context.Context, input types.List, diagnostics *diag.Diagnostics) bool {
	if input.IsNull() || input.IsUnknown() {
		return false
	}
	var containers []policyContainerModel
	diagnostics.Append(input.ElementsAs(ctx, &containers, false)...)
	for _, container := range containers {
		for _, items := range []types.List{container.Web, container.API} {
			if !items.IsNull() && !items.IsUnknown() && len(items.Elements()) > 0 {
				return true
			}
		}
	}
	return false
}

func policyItemsFromAPI(ctx context.Context, input []policyItemAPIModel, diagnostics *diag.Diagnostics) types.List {
	items := make([]policyItemModel, 0, len(input))
	for _, item := range input {
		items = append(items, policyItemModel{Type: types.StringValue(item.Type), ID: types.StringValue(strconv.FormatInt(item.ID, 10))})
	}
	result, diags := types.ListValueFrom(ctx, policyItemObjectType(), items)
	diagnostics.Append(diags...)
	return result
}

func stringIDsToInt64(ctx context.Context, input types.Set, diagnostics *diag.Diagnostics) []int64 {
	if input.IsNull() || input.IsUnknown() {
		return nil
	}
	var configured []string
	diagnostics.Append(input.ElementsAs(ctx, &configured, false)...)
	result := make([]int64, 0, len(configured))
	for _, value := range configured {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			diagnostics.AddError("Invalid PingAccess ID", "IDs must be decimal integers: "+err.Error())
			continue
		}
		result = append(result, id)
	}
	return result
}

func int64IDsToStringSet(ctx context.Context, input []int64, target *types.Set, diagnostics *diag.Diagnostics) {
	result := make([]string, 0, len(input))
	for _, id := range input {
		result = append(result, strconv.FormatInt(id, 10))
	}
	setStringSet(ctx, result, target, diagnostics)
}
