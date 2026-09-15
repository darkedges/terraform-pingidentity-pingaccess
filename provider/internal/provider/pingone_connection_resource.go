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
	_ resource.Resource                = (*pingOneConnectionResource)(nil)
	_ resource.ResourceWithConfigure   = (*pingOneConnectionResource)(nil)
	_ resource.ResourceWithImportState = (*pingOneConnectionResource)(nil)
)

type pingOneConnectionResource struct{ client *client.Client }
type pingOneConnectionModel struct {
	ID                        types.String `tfsdk:"id"`
	Name                      types.String `tfsdk:"name"`
	Description               types.String `tfsdk:"description"`
	Credential                types.String `tfsdk:"credential"`
	UseProxy                  types.Bool   `tfsdk:"use_proxy"`
	TrustedCertificateGroupID types.Int64  `tfsdk:"trusted_certificate_group_id"`
	SSLProtocols              types.List   `tfsdk:"ssl_protocols"`
	SSLCiphers                types.List   `tfsdk:"ssl_ciphers"`
}
type pingOneConnectionAPIModel struct {
	ID                        json.RawMessage      `json:"id,omitempty"`
	Name                      string               `json:"name"`
	Description               string               `json:"description,omitempty"`
	Credential                *hiddenFieldAPIModel `json:"credential,omitempty"`
	UseProxy                  bool                 `json:"useProxy,omitempty"`
	TrustedCertificateGroupID int64                `json:"trustedCertificateGroupId,omitempty"`
	SSLProtocols              []string             `json:"sslProtocols"`
	SSLCiphers                []string             `json:"sslCiphers"`
}

func NewPingOneConnectionResource() resource.Resource { return &pingOneConnectionResource{} }
func (r *pingOneConnectionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pingone_connection"
}
func (r *pingOneConnectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingOne connection.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "name": schema.StringAttribute{Required: true}, "description": schema.StringAttribute{Optional: true}, "credential": schema.StringAttribute{Optional: true, Sensitive: true}, "use_proxy": schema.BoolAttribute{Optional: true}, "trusted_certificate_group_id": schema.Int64Attribute{Optional: true}, "ssl_protocols": schema.ListAttribute{Required: true, ElementType: types.StringType}, "ssl_ciphers": schema.ListAttribute{Required: true, ElementType: types.StringType}}}
}
func (r *pingOneConnectionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *pingOneConnectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pingOneConnectionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result pingOneConnectionAPIModel
	if err := r.client.Create(ctx, "pingone/connections", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "PingOne connection", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *pingOneConnectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pingOneConnectionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result pingOneConnectionAPIModel
	if err := r.client.Read(ctx, "pingone/connections", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("PingOne connection", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *pingOneConnectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan pingOneConnectionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result pingOneConnectionAPIModel
	if err := r.client.Update(ctx, "pingone/connections", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "PingOne connection", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *pingOneConnectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state pingOneConnectionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "pingone/connections", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "PingOne connection", err)...)
	}
}
func (r *pingOneConnectionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m pingOneConnectionModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) pingOneConnectionAPIModel {
	var protocols, ciphers []string
	if !m.SSLProtocols.IsNull() && !m.SSLProtocols.IsUnknown() {
		diagnostics.Append(m.SSLProtocols.ElementsAs(ctx, &protocols, false)...)
	}
	if !m.SSLCiphers.IsNull() && !m.SSLCiphers.IsUnknown() {
		diagnostics.Append(m.SSLCiphers.ElementsAs(ctx, &ciphers, false)...)
	}
	var credential *hiddenFieldAPIModel
	if !m.Credential.IsNull() && !m.Credential.IsUnknown() && m.Credential.ValueString() != "" {
		credential = &hiddenFieldAPIModel{Value: m.Credential.ValueString()}
	}
	return pingOneConnectionAPIModel{Name: m.Name.ValueString(), Description: m.Description.ValueString(), Credential: credential, UseProxy: m.UseProxy.ValueBool(), TrustedCertificateGroupID: m.TrustedCertificateGroupID.ValueInt64(), SSLProtocols: protocols, SSLCiphers: ciphers}
}
func (m *pingOneConnectionModel) fromAPI(ctx context.Context, api pingOneConnectionAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Description = types.StringValue(api.Description)
	m.UseProxy = types.BoolValue(api.UseProxy)
	m.TrustedCertificateGroupID = types.Int64Value(api.TrustedCertificateGroupID)
	if api.Credential != nil && api.Credential.Value != "" {
		m.Credential = types.StringValue(api.Credential.Value)
	}
	protocols, diags := types.ListValueFrom(ctx, types.StringType, api.SSLProtocols)
	diagnostics.Append(diags...)
	m.SSLProtocols = protocols
	ciphers, diags := types.ListValueFrom(ctx, types.StringType, api.SSLCiphers)
	diagnostics.Append(diags...)
	m.SSLCiphers = ciphers
}
