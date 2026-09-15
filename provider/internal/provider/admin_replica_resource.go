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
	_ resource.Resource                = (*adminReplicaResource)(nil)
	_ resource.ResourceWithConfigure   = (*adminReplicaResource)(nil)
	_ resource.ResourceWithImportState = (*adminReplicaResource)(nil)
)

type adminReplicaResource struct{ client *client.Client }
type adminReplicaModel struct {
	ID                       types.String `tfsdk:"id"`
	Name                     types.String `tfsdk:"name"`
	Description              types.String `tfsdk:"description"`
	ConfigReplicationEnabled types.Bool   `tfsdk:"config_replication_enabled"`
	Keys                     types.String `tfsdk:"keys"`
	HTTPProxyID              types.Int64  `tfsdk:"http_proxy_id"`
	HTTPSProxyID             types.Int64  `tfsdk:"https_proxy_id"`
	HostPort                 types.String `tfsdk:"host_port"`
	SelectedCertificateID    types.Int64  `tfsdk:"selected_certificate_id"`
	CertificateHash          types.String `tfsdk:"certificate_hash"`
}
type adminReplicaAPIModel struct {
	ID                       json.RawMessage `json:"id,omitempty"`
	Name                     string          `json:"name"`
	Description              string          `json:"description,omitempty"`
	ConfigReplicationEnabled bool            `json:"configReplicationEnabled,omitempty"`
	Keys                     json.RawMessage `json:"keys,omitempty"`
	HTTPProxyID              int64           `json:"httpProxyId,omitempty"`
	HTTPSProxyID             int64           `json:"httpsProxyId,omitempty"`
	HostPort                 string          `json:"hostPort"`
	SelectedCertificateID    int64           `json:"selectedCertificateId,omitempty"`
	CertificateHash          json.RawMessage `json:"certificateHash,omitempty"`
}

func NewAdminReplicaResource() resource.Resource { return &adminReplicaResource{} }
func (r *adminReplicaResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_admin_replica"
}
func (r *adminReplicaResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess replica administrator.", Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "name": schema.StringAttribute{Required: true}, "description": schema.StringAttribute{Optional: true}, "config_replication_enabled": schema.BoolAttribute{Optional: true}, "keys": schema.StringAttribute{Optional: true, MarkdownDescription: "Replica public keys encoded as JSON."}, "http_proxy_id": schema.Int64Attribute{Optional: true}, "https_proxy_id": schema.Int64Attribute{Optional: true}, "host_port": schema.StringAttribute{Required: true}, "selected_certificate_id": schema.Int64Attribute{Optional: true}, "certificate_hash": schema.StringAttribute{Optional: true, MarkdownDescription: "Certificate hash encoded as JSON."},
	}}
}
func (r *adminReplicaResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *adminReplicaResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan adminReplicaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result adminReplicaAPIModel
	if err := r.client.Create(ctx, "adminConfig/replicaAdmins", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "admin replica", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *adminReplicaResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state adminReplicaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result adminReplicaAPIModel
	if err := r.client.Read(ctx, "adminConfig/replicaAdmins", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("admin replica", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *adminReplicaResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan adminReplicaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result adminReplicaAPIModel
	if err := r.client.Update(ctx, "adminConfig/replicaAdmins", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "admin replica", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *adminReplicaResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state adminReplicaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "adminConfig/replicaAdmins", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "admin replica", err)...)
	}
}
func (r *adminReplicaResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m adminReplicaModel) toAPI(diagnostics *diag.Diagnostics) adminReplicaAPIModel {
	return adminReplicaAPIModel{Name: m.Name.ValueString(), Description: m.Description.ValueString(), ConfigReplicationEnabled: m.ConfigReplicationEnabled.ValueBool(), Keys: adminJSONValue(m.Keys.ValueString(), "keys", diagnostics), HTTPProxyID: m.HTTPProxyID.ValueInt64(), HTTPSProxyID: m.HTTPSProxyID.ValueInt64(), HostPort: m.HostPort.ValueString(), SelectedCertificateID: m.SelectedCertificateID.ValueInt64(), CertificateHash: adminJSONValue(m.CertificateHash.ValueString(), "certificate_hash", diagnostics)}
}
func (m *adminReplicaModel) fromAPI(api adminReplicaAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Description = types.StringValue(api.Description)
	m.ConfigReplicationEnabled = types.BoolValue(api.ConfigReplicationEnabled)
	m.HTTPProxyID = types.Int64Value(api.HTTPProxyID)
	m.HTTPSProxyID = types.Int64Value(api.HTTPSProxyID)
	m.HostPort = types.StringValue(api.HostPort)
	m.SelectedCertificateID = types.Int64Value(api.SelectedCertificateID)
	if len(api.Keys) > 0 && string(api.Keys) != "null" {
		m.Keys = types.StringValue(string(api.Keys))
	}
	if len(api.CertificateHash) > 0 && string(api.CertificateHash) != "null" {
		m.CertificateHash = types.StringValue(string(api.CertificateHash))
	}
}
func adminJSONValue(value, field string, diagnostics *diag.Diagnostics) json.RawMessage {
	if value == "" {
		return nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		diagnostics.AddError("Invalid admin replica "+field, field+" must contain valid JSON: "+err.Error())
		return nil
	}
	if _, ok := decoded.([]any); field == "keys" && !ok {
		diagnostics.AddError("Invalid admin replica "+field, field+" must contain a JSON array")
		return nil
	}
	if _, ok := decoded.(map[string]any); field != "keys" && !ok {
		diagnostics.AddError("Invalid admin replica "+field, field+" must contain a JSON object")
		return nil
	}
	return json.RawMessage(value)
}
