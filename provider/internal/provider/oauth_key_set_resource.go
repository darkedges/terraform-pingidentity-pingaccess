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

type oauthKeySetResource struct{ client *client.Client }
type oauthKeySetModel struct {
	ID     types.String `tfsdk:"id"`
	Nonce  types.String `tfsdk:"nonce"`
	KeySet types.String `tfsdk:"key_set"`
}

var (
	_ resource.Resource                = (*oauthKeySetResource)(nil)
	_ resource.ResourceWithConfigure   = (*oauthKeySetResource)(nil)
	_ resource.ResourceWithImportState = (*oauthKeySetResource)(nil)
)

func NewOAuthKeySetResource() resource.Resource { return &oauthKeySetResource{} }
func (r *oauthKeySetResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_oauth_key_set"
}
func (r *oauthKeySetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess encrypted OAuth key set.", Attributes: map[string]schema.Attribute{
		"id":    schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"nonce": schema.StringAttribute{Required: true, Sensitive: true}, "key_set": schema.StringAttribute{Required: true, Sensitive: true},
	}}
}
func (r *oauthKeySetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *oauthKeySetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan oauthKeySetModel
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
func (r *oauthKeySetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state oauthKeySetModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result struct {
		Nonce  string `json:"nonce"`
		KeySet string `json:"keySet"`
	}
	if err := r.client.Do(ctx, "GET", "oauthKeyManagement/keySet", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("OAuth key set", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.ID = types.StringValue("singleton")
	state.Nonce = types.StringValue(result.Nonce)
	state.KeySet = types.StringValue(result.KeySet)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *oauthKeySetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan oauthKeySetModel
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
func (r *oauthKeySetResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
func (r *oauthKeySetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (r *oauthKeySetResource) write(ctx context.Context, model *oauthKeySetModel, diagnostics *diag.Diagnostics) {
	body := map[string]string{"nonce": model.Nonce.ValueString(), "keySet": model.KeySet.ValueString()}
	var result map[string]any
	if err := r.client.Do(ctx, "PUT", "oauthKeyManagement/keySet", body, &result); err != nil {
		diagnostics.Append(operationError("update", "OAuth key set", err)...)
		return
	}
	model.ID = types.StringValue("singleton")
}
