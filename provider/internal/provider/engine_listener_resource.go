package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*engineListenerResource)(nil)
	_ resource.ResourceWithConfigure   = (*engineListenerResource)(nil)
	_ resource.ResourceWithImportState = (*engineListenerResource)(nil)
)

type engineListenerResource struct{ client *client.Client }
type engineListenerModel struct {
	ID                        types.String `tfsdk:"id"`
	Name                      types.String `tfsdk:"name"`
	Port                      types.Int64  `tfsdk:"port"`
	Secure                    types.Bool   `tfsdk:"secure"`
	TrustedCertificateGroupID types.Int64  `tfsdk:"trusted_certificate_group_id"`
}
type engineListenerAPIModel struct {
	ID                        json.RawMessage `json:"id,omitempty"`
	Name                      string          `json:"name"`
	Port                      int64           `json:"port"`
	Secure                    bool            `json:"secure"`
	TrustedCertificateGroupID int64           `json:"trustedCertificateGroupId,omitempty"`
}

func NewEngineListenerResource() resource.Resource { return &engineListenerResource{} }
func (r *engineListenerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_engine_listener"
}
func (r *engineListenerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess engine listener.", Attributes: map[string]schema.Attribute{
		"id":   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name": schema.StringAttribute{Required: true}, "port": schema.Int64Attribute{Required: true},
		"secure":                       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"trusted_certificate_group_id": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
	}}
}
func (r *engineListenerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *engineListenerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan engineListenerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result engineListenerAPIModel
	if err := r.client.Create(ctx, "engineListeners", plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "engine listener", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *engineListenerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state engineListenerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result engineListenerAPIModel
	if err := r.client.Read(ctx, "engineListeners", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("engine listener", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *engineListenerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan engineListenerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result engineListenerAPIModel
	if err := r.client.Update(ctx, "engineListeners", plan.ID.ValueString(), plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "engine listener", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *engineListenerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state engineListenerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "engineListeners", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "engine listener", err)...)
	}
}
func (r *engineListenerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m engineListenerModel) toAPI() engineListenerAPIModel {
	return engineListenerAPIModel{Name: m.Name.ValueString(), Port: m.Port.ValueInt64(), Secure: m.Secure.ValueBool(), TrustedCertificateGroupID: m.TrustedCertificateGroupID.ValueInt64()}
}
func (m *engineListenerModel) fromAPI(api engineListenerAPIModel) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Port = types.Int64Value(api.Port)
	m.Secure = types.BoolValue(api.Secure)
	m.TrustedCertificateGroupID = types.Int64Value(api.TrustedCertificateGroupID)
}
