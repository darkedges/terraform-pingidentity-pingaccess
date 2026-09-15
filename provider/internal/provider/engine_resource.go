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
	_ resource.Resource                = (*engineResource)(nil)
	_ resource.ResourceWithConfigure   = (*engineResource)(nil)
	_ resource.ResourceWithImportState = (*engineResource)(nil)
)

type engineResource struct{ client *client.Client }

type engineModel struct {
	ID                       types.String `tfsdk:"id"`
	Name                     types.String `tfsdk:"name"`
	Description              types.String `tfsdk:"description"`
	ConfigReplicationEnabled types.Bool   `tfsdk:"config_replication_enabled"`
	Keys                     types.String `tfsdk:"keys"`
	HTTPProxyID              types.Int64  `tfsdk:"http_proxy_id"`
	HTTPSProxyID             types.Int64  `tfsdk:"https_proxy_id"`
	SelectedCertificateID    types.Int64  `tfsdk:"selected_certificate_id"`
	CertificateHash          types.String `tfsdk:"certificate_hash"`
}

type engineAPIModel struct {
	ID                       json.RawMessage `json:"id,omitempty"`
	Name                     string          `json:"name"`
	Description              string          `json:"description,omitempty"`
	ConfigReplicationEnabled bool            `json:"configReplicationEnabled,omitempty"`
	Keys                     json.RawMessage `json:"keys,omitempty"`
	HTTPProxyID              int64           `json:"httpProxyId,omitempty"`
	HTTPSProxyID             int64           `json:"httpsProxyId,omitempty"`
	SelectedCertificateID    int64           `json:"selectedCertificateId,omitempty"`
	CertificateHash          json.RawMessage `json:"certificateHash,omitempty"`
}

func NewEngineResource() resource.Resource { return &engineResource{} }

func (r *engineResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_engine"
}

func (r *engineResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess engine.", Attributes: map[string]schema.Attribute{
		"id":                         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":                       schema.StringAttribute{Required: true},
		"description":                schema.StringAttribute{Optional: true},
		"config_replication_enabled": schema.BoolAttribute{Optional: true},
		"keys":                       schema.StringAttribute{Optional: true, MarkdownDescription: "Engine public keys encoded as a JSON array."},
		"http_proxy_id":              schema.Int64Attribute{Optional: true},
		"https_proxy_id":             schema.Int64Attribute{Optional: true},
		"selected_certificate_id":    schema.Int64Attribute{Optional: true},
		"certificate_hash":           schema.StringAttribute{Optional: true, MarkdownDescription: "Certificate hash encoded as a JSON object."},
	}}
}

func (r *engineResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *engineResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan engineModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result engineAPIModel
	if err := r.client.Create(ctx, "engines", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "engine", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *engineResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state engineModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result engineAPIModel
	if err := r.client.Read(ctx, "engines", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("engine", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *engineResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan engineModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result engineAPIModel
	if err := r.client.Update(ctx, "engines", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "engine", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *engineResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state engineModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "engines", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "engine", err)...)
	}
}

func (r *engineResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m engineModel) toAPI(diagnostics *diag.Diagnostics) engineAPIModel {
	return engineAPIModel{Name: m.Name.ValueString(), Description: m.Description.ValueString(), ConfigReplicationEnabled: m.ConfigReplicationEnabled.ValueBool(), HTTPProxyID: m.HTTPProxyID.ValueInt64(), HTTPSProxyID: m.HTTPSProxyID.ValueInt64(), SelectedCertificateID: m.SelectedCertificateID.ValueInt64(), Keys: engineJSONValue(m.Keys.ValueString(), "keys", diagnostics), CertificateHash: engineJSONValue(m.CertificateHash.ValueString(), "certificate_hash", diagnostics)}
}

func (m *engineModel) fromAPI(api engineAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Description = types.StringValue(api.Description)
	m.ConfigReplicationEnabled = types.BoolValue(api.ConfigReplicationEnabled)
	m.HTTPProxyID = types.Int64Value(api.HTTPProxyID)
	m.HTTPSProxyID = types.Int64Value(api.HTTPSProxyID)
	m.SelectedCertificateID = types.Int64Value(api.SelectedCertificateID)
	if len(api.Keys) > 0 && string(api.Keys) != "null" {
		m.Keys = types.StringValue(string(api.Keys))
	}
	if len(api.CertificateHash) > 0 && string(api.CertificateHash) != "null" {
		m.CertificateHash = types.StringValue(string(api.CertificateHash))
	}
}

func engineJSONValue(value, field string, diagnostics *diag.Diagnostics) json.RawMessage {
	if value == "" {
		return nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		diagnostics.AddError("Invalid engine "+field, field+" must contain valid JSON: "+err.Error())
		return nil
	}
	if field == "keys" {
		if _, ok := decoded.([]any); !ok {
			diagnostics.AddError("Invalid engine "+field, field+" must contain a JSON array")
			return nil
		}
	} else if _, ok := decoded.(map[string]any); !ok {
		diagnostics.AddError("Invalid engine "+field, field+" must contain a JSON object")
		return nil
	}
	return json.RawMessage(value)
}
