package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*rulesetResource)(nil)
	_ resource.ResourceWithConfigure   = (*rulesetResource)(nil)
	_ resource.ResourceWithImportState = (*rulesetResource)(nil)
)

type rulesetResource struct{ client *client.Client }

type rulesetModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	SuccessCriteria types.String `tfsdk:"success_criteria"`
	ElementType     types.String `tfsdk:"element_type"`
	Policy          types.List   `tfsdk:"policy"`
}

type rulesetAPIModel struct {
	ID              json.RawMessage `json:"id,omitempty"`
	Name            string          `json:"name"`
	SuccessCriteria string          `json:"successCriteria,omitempty"`
	ElementType     string          `json:"elementType,omitempty"`
	Policy          []int64         `json:"policy"`
}

func NewRulesetResource() resource.Resource { return &rulesetResource{} }

func (r *rulesetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ruleset"
}

func (r *rulesetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess ruleset.", Attributes: map[string]schema.Attribute{
		"id":               schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":             schema.StringAttribute{Required: true},
		"success_criteria": schema.StringAttribute{Optional: true, MarkdownDescription: "SuccessIfAllSucceed or SuccessIfAnyOneSucceeds."},
		"element_type":     schema.StringAttribute{Optional: true, MarkdownDescription: "Rule or RuleSet."},
		"policy":           schema.ListAttribute{Required: true, ElementType: types.Int64Type, MarkdownDescription: "Ordered policy IDs assigned to this ruleset."},
	}}
}

func (r *rulesetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *rulesetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan rulesetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result rulesetAPIModel
	if err := r.client.Create(ctx, "rulesets", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "ruleset", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *rulesetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state rulesetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result rulesetAPIModel
	if err := r.client.Read(ctx, "rulesets", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("ruleset", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *rulesetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan rulesetModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result rulesetAPIModel
	if err := r.client.Update(ctx, "rulesets", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "ruleset", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *rulesetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state rulesetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "rulesets", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "ruleset", err)...)
	}
}

func (r *rulesetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m rulesetModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) rulesetAPIModel {
	var policy []int64
	if !m.Policy.IsNull() && !m.Policy.IsUnknown() {
		diagnostics.Append(m.Policy.ElementsAs(ctx, &policy, false)...)
	}
	return rulesetAPIModel{Name: m.Name.ValueString(), SuccessCriteria: m.SuccessCriteria.ValueString(), ElementType: m.ElementType.ValueString(), Policy: policy}
}

func (m *rulesetModel) fromAPI(ctx context.Context, api rulesetAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	if api.SuccessCriteria != "" || !m.SuccessCriteria.IsNull() {
		m.SuccessCriteria = types.StringValue(api.SuccessCriteria)
	}
	if api.ElementType != "" || !m.ElementType.IsNull() {
		m.ElementType = types.StringValue(api.ElementType)
	}
	value, diags := types.ListValueFrom(ctx, types.Int64Type, api.Policy)
	diagnostics.Append(diags...)
	m.Policy = value
}
