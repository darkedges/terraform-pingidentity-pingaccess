package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

type oauthKeyManagementResource struct{ client *client.Client }
type oauthKeyManagementModel struct {
	ID                 types.String `tfsdk:"id"`
	KeyRollEnabled     types.Bool   `tfsdk:"key_roll_enabled"`
	KeyRollPeriodHours types.Int64  `tfsdk:"key_roll_period_hours"`
	SigningAlgorithm   types.String `tfsdk:"signing_algorithm"`
}

var (
	_ resource.Resource                = (*oauthKeyManagementResource)(nil)
	_ resource.ResourceWithConfigure   = (*oauthKeyManagementResource)(nil)
	_ resource.ResourceWithImportState = (*oauthKeyManagementResource)(nil)
)

func NewOAuthKeyManagementResource() resource.Resource { return &oauthKeyManagementResource{} }

func (r *oauthKeyManagementResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_oauth_key_management"
}

func (r *oauthKeyManagementResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess OAuth key-management settings.", Attributes: map[string]schema.Attribute{
		"id":                    schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"key_roll_enabled":      schema.BoolAttribute{Optional: true},
		"key_roll_period_hours": schema.Int64Attribute{Optional: true},
		"signing_algorithm":     schema.StringAttribute{Optional: true},
	}}
}

func (r *oauthKeyManagementResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *oauthKeyManagementResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan oauthKeyManagementModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *oauthKeyManagementResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state oauthKeyManagementModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result struct {
		KeyRollEnabled     bool   `json:"keyRollEnabled"`
		KeyRollPeriodHours int64  `json:"keyRollPeriodInHours"`
		SigningAlgorithm   string `json:"signingAlgorithm"`
	}
	if err := r.client.Do(ctx, "GET", "oauthKeyManagement", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("OAuth key management", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.ID = types.StringValue("singleton")
	state.KeyRollEnabled = types.BoolValue(result.KeyRollEnabled)
	state.KeyRollPeriodHours = types.Int64Value(result.KeyRollPeriodHours)
	state.SigningAlgorithm = types.StringValue(result.SigningAlgorithm)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *oauthKeyManagementResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan oauthKeyManagementModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *oauthKeyManagementResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "oauthKeyManagement", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "OAuth key management", err)...)
	}
}

func (r *oauthKeyManagementResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *oauthKeyManagementResource) write(ctx context.Context, model *oauthKeyManagementModel, diagnostics *diag.Diagnostics) {
	body := map[string]any{}
	if !model.KeyRollEnabled.IsNull() && !model.KeyRollEnabled.IsUnknown() {
		body["keyRollEnabled"] = model.KeyRollEnabled.ValueBool()
	}
	if !model.KeyRollPeriodHours.IsNull() && !model.KeyRollPeriodHours.IsUnknown() {
		body["keyRollPeriodInHours"] = model.KeyRollPeriodHours.ValueInt64()
	}
	if !model.SigningAlgorithm.IsNull() && !model.SigningAlgorithm.IsUnknown() {
		body["signingAlgorithm"] = model.SigningAlgorithm.ValueString()
	}
	var result map[string]any
	if err := r.client.Do(ctx, "PUT", "oauthKeyManagement", body, &result); err != nil {
		diagnostics.Append(operationError("update", "OAuth key management", err)...)
		return
	}
	model.ID = types.StringValue("singleton")
	if value, ok := result["keyRollEnabled"].(bool); ok {
		model.KeyRollEnabled = types.BoolValue(value)
	}
	if value, ok := result["keyRollPeriodInHours"].(float64); ok {
		model.KeyRollPeriodHours = types.Int64Value(int64(value))
	}
	if value, ok := result["signingAlgorithm"].(string); ok {
		model.SigningAlgorithm = types.StringValue(value)
	}
}
