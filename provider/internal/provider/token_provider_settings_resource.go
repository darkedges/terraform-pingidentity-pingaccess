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

type tokenProviderSettingsResource struct{ client *client.Client }
type tokenProviderSettingsModel struct {
	ID            types.String `tfsdk:"id"`
	UseThirdParty types.Bool   `tfsdk:"use_third_party"`
	Type          types.String `tfsdk:"type"`
}

var (
	_ resource.Resource                = (*tokenProviderSettingsResource)(nil)
	_ resource.ResourceWithConfigure   = (*tokenProviderSettingsResource)(nil)
	_ resource.ResourceWithImportState = (*tokenProviderSettingsResource)(nil)
)

func NewTokenProviderSettingsResource() resource.Resource { return &tokenProviderSettingsResource{} }
func (r *tokenProviderSettingsResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_token_provider_settings"
}
func (r *tokenProviderSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess token-provider selection.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "use_third_party": schema.BoolAttribute{Optional: true}, "type": schema.StringAttribute{Optional: true}}}
}
func (r *tokenProviderSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *tokenProviderSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan tokenProviderSettingsModel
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
func (r *tokenProviderSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state tokenProviderSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result map[string]any
	if err := r.client.Do(ctx, "GET", "tokenProvider/settings", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("token provider settings", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.ID = types.StringValue("singleton")
	if v, ok := result["useThirdParty"].(bool); ok {
		state.UseThirdParty = types.BoolValue(v)
	}
	if v, ok := result["type"].(string); ok {
		state.Type = types.StringValue(v)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *tokenProviderSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan tokenProviderSettingsModel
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
func (r *tokenProviderSettingsResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "tokenProvider/settings", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "token provider settings", err)...)
	}
}
func (r *tokenProviderSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (r *tokenProviderSettingsResource) write(ctx context.Context, model *tokenProviderSettingsModel, diagnostics *diag.Diagnostics) {
	body := map[string]any{}
	if !model.UseThirdParty.IsNull() && !model.UseThirdParty.IsUnknown() {
		body["useThirdParty"] = model.UseThirdParty.ValueBool()
	}
	if !model.Type.IsNull() && !model.Type.IsUnknown() {
		body["type"] = model.Type.ValueString()
	}
	var result map[string]any
	if err := r.client.Do(ctx, "PUT", "tokenProvider/settings", body, &result); err != nil {
		diagnostics.Append(operationError("update", "token provider settings", err)...)
		return
	}
	model.ID = types.StringValue("singleton")
	if v, ok := result["useThirdParty"].(bool); ok {
		model.UseThirdParty = types.BoolValue(v)
	}
	if v, ok := result["type"].(string); ok {
		model.Type = types.StringValue(v)
	}
}
