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

type staticOAuthOIDCKeysResource struct{ client *client.Client }
type staticOAuthOIDCKeysModel struct {
	ID            types.String `tfsdk:"id"`
	Enabled       types.Bool   `tfsdk:"enabled"`
	Configuration types.String `tfsdk:"configuration"`
}

var (
	_ resource.Resource                = (*staticOAuthOIDCKeysResource)(nil)
	_ resource.ResourceWithConfigure   = (*staticOAuthOIDCKeysResource)(nil)
	_ resource.ResourceWithImportState = (*staticOAuthOIDCKeysResource)(nil)
)

func NewStaticOAuthOIDCKeysResource() resource.Resource { return &staticOAuthOIDCKeysResource{} }
func (r *staticOAuthOIDCKeysResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_static_oauth_oidc_keys"
}
func (r *staticOAuthOIDCKeysResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess static OAuth/OIDC key settings.", Attributes: map[string]schema.Attribute{
		"id":      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"enabled": schema.BoolAttribute{Optional: true}, "configuration": schema.StringAttribute{Optional: true, MarkdownDescription: "Algorithm-specific certificate references encoded as JSON."},
	}}
}
func (r *staticOAuthOIDCKeysResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *staticOAuthOIDCKeysResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan staticOAuthOIDCKeysModel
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
func (r *staticOAuthOIDCKeysResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state staticOAuthOIDCKeysModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result map[string]any
	if err := r.client.Do(ctx, "GET", "keyPairs/oauthOpenIdConnect", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("static OAuth/OIDC keys", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	r.fromAPI(&state, result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *staticOAuthOIDCKeysResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan staticOAuthOIDCKeysModel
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
func (r *staticOAuthOIDCKeysResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "keyPairs/oauthOpenIdConnect", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "static OAuth/OIDC keys", err)...)
	}
}
func (r *staticOAuthOIDCKeysResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (r *staticOAuthOIDCKeysResource) write(ctx context.Context, model *staticOAuthOIDCKeysModel, diagnostics *diag.Diagnostics) {
	body := map[string]any{}
	if !model.Enabled.IsNull() && !model.Enabled.IsUnknown() {
		body["enabled"] = model.Enabled.ValueBool()
	}
	if !model.Configuration.IsNull() && !model.Configuration.IsUnknown() && model.Configuration.ValueString() != "" {
		var config map[string]any
		if err := json.Unmarshal([]byte(model.Configuration.ValueString()), &config); err != nil {
			diagnostics.AddError("Invalid static OAuth/OIDC key configuration", err.Error())
			return
		}
		for key, value := range config {
			body[key] = value
		}
	}
	var result map[string]any
	if err := r.client.Do(ctx, "PUT", "keyPairs/oauthOpenIdConnect", body, &result); err != nil {
		diagnostics.Append(operationError("update", "static OAuth/OIDC keys", err)...)
		return
	}
	r.fromAPI(model, result)
}
func (r *staticOAuthOIDCKeysResource) fromAPI(model *staticOAuthOIDCKeysModel, result map[string]any) {
	model.ID = types.StringValue("singleton")
	if value, ok := result["enabled"].(bool); ok {
		model.Enabled = types.BoolValue(value)
	}
	encoded, _ := json.Marshal(result)
	model.Configuration = types.StringValue(string(encoded))
}
