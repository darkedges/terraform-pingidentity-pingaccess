package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*authTokenManagementResource)(nil)
	_ resource.ResourceWithConfigure   = (*authTokenManagementResource)(nil)
	_ resource.ResourceWithImportState = (*authTokenManagementResource)(nil)
)

type authTokenManagementResource struct{ client *client.Client }
type authTokenManagementModel struct {
	ID                   types.String `tfsdk:"id"`
	Issuer               types.String `tfsdk:"issuer"`
	KeyRollEnabled       types.Bool   `tfsdk:"key_roll_enabled"`
	KeyRollPeriodInHours types.Int64  `tfsdk:"key_roll_period_in_hours"`
	SigningAlgorithm     types.String `tfsdk:"signing_algorithm"`
}
type authTokenManagementAPIModel struct {
	Issuer               string `json:"issuer"`
	KeyRollEnabled       bool   `json:"keyRollEnabled"`
	KeyRollPeriodInHours int64  `json:"keyRollPeriodInHours"`
	SigningAlgorithm     string `json:"signingAlgorithm"`
}

func NewAuthTokenManagementResource() resource.Resource { return &authTokenManagementResource{} }
func (r *authTokenManagementResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_auth_token_management"
}
func (r *authTokenManagementResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Manages PingAccess's singleton auth-token management settings.", Attributes: map[string]schema.Attribute{
		"id":                       schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"issuer":                   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("PingAccessAuthToken")},
		"key_roll_enabled":         schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"key_roll_period_in_hours": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(24)},
		"signing_algorithm":        schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("P-256")},
	}}
}
func (r *authTokenManagementResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *authTokenManagementResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan authTokenManagementModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}
func (r *authTokenManagementResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state authTokenManagementModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result authTokenManagementAPIModel
	if err := r.client.Do(ctx, "GET", "authTokenManagement", nil, &result); err != nil {
		resp.Diagnostics.Append(operationError("read", "auth-token management", err)...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *authTokenManagementResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan authTokenManagementModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}
func (r *authTokenManagementResource) update(ctx context.Context, plan *authTokenManagementModel, diagnostics *diag.Diagnostics) {
	var result authTokenManagementAPIModel
	if err := r.client.Do(ctx, "PUT", "authTokenManagement", plan.toAPI(), &result); err != nil {
		diagnostics.Append(operationError("update", "auth-token management", err)...)
		return
	}
	plan.fromAPI(result)
}
func (r *authTokenManagementResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "authTokenManagement", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("reset", "auth-token management", err)...)
	}
}
func (r *authTokenManagementResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m authTokenManagementModel) toAPI() authTokenManagementAPIModel {
	return authTokenManagementAPIModel{Issuer: m.Issuer.ValueString(), KeyRollEnabled: m.KeyRollEnabled.ValueBool(), KeyRollPeriodInHours: m.KeyRollPeriodInHours.ValueInt64(), SigningAlgorithm: m.SigningAlgorithm.ValueString()}
}
func (m *authTokenManagementModel) fromAPI(api authTokenManagementAPIModel) {
	m.ID = types.StringValue("auth_token_management")
	m.Issuer = types.StringValue(api.Issuer)
	m.KeyRollEnabled = types.BoolValue(api.KeyRollEnabled)
	m.KeyRollPeriodInHours = types.Int64Value(api.KeyRollPeriodInHours)
	m.SigningAlgorithm = types.StringValue(api.SigningAlgorithm)
}
