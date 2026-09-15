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
	_ resource.Resource                = (*agentResource)(nil)
	_ resource.ResourceWithConfigure   = (*agentResource)(nil)
	_ resource.ResourceWithImportState = (*agentResource)(nil)
)

// agentResource exposes the stable fields of the PingAccess Agent model while
// retaining the installation-specific key/IP-source structures as JSON.
type agentResource struct{ client *client.Client }

type agentModel struct {
	ID                          types.String `tfsdk:"id"`
	Name                        types.String `tfsdk:"name"`
	Description                 types.String `tfsdk:"description"`
	Hostname                    types.String `tfsdk:"hostname"`
	Port                        types.Int64  `tfsdk:"port"`
	SharedSecretIDs             types.Set    `tfsdk:"shared_secret_ids"`
	OverrideIPSource            types.Bool   `tfsdk:"override_ip_source"`
	IPSource                    types.String `tfsdk:"ip_source"`
	FailoverHosts               types.List   `tfsdk:"failover_hosts"`
	FailedRetryTimeout          types.Int64  `tfsdk:"failed_retry_timeout"`
	MaxRetries                  types.Int64  `tfsdk:"max_retries"`
	UnknownResourceMode         types.String `tfsdk:"unknown_resource_mode"`
	Keys                        types.String `tfsdk:"keys"`
	RequiresTokenAuthentication types.Bool   `tfsdk:"requires_token_authentication"`
	SelectedCertificateID       types.Int64  `tfsdk:"selected_certificate_id"`
	CertificateHash             types.String `tfsdk:"certificate_hash"`
}

type agentAPIModel struct {
	ID                          json.RawMessage `json:"id,omitempty"`
	Name                        string          `json:"name"`
	Description                 string          `json:"description,omitempty"`
	Hostname                    string          `json:"hostname"`
	Port                        int64           `json:"port"`
	SharedSecretIDs             []int64         `json:"sharedSecretIds"`
	OverrideIPSource            bool            `json:"overrideIpSource,omitempty"`
	IPSource                    json.RawMessage `json:"ipSource,omitempty"`
	FailoverHosts               []string        `json:"failoverHosts,omitempty"`
	FailedRetryTimeout          int64           `json:"failedRetryTimeout,omitempty"`
	MaxRetries                  int64           `json:"maxRetries,omitempty"`
	UnknownResourceMode         string          `json:"unknownResourceMode,omitempty"`
	Keys                        json.RawMessage `json:"keys,omitempty"`
	RequiresTokenAuthentication bool            `json:"requiresTokenAuthentication,omitempty"`
	SelectedCertificateID       int64           `json:"selectedCertificateId,omitempty"`
	CertificateHash             json.RawMessage `json:"certificateHash,omitempty"`
}

func NewAgentResource() resource.Resource { return &agentResource{} }

func (r *agentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_agent"
}

func (r *agentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess agent.", Attributes: map[string]schema.Attribute{
		"id":                            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":                          schema.StringAttribute{Required: true},
		"description":                   schema.StringAttribute{Optional: true},
		"hostname":                      schema.StringAttribute{Required: true},
		"port":                          schema.Int64Attribute{Required: true},
		"shared_secret_ids":             schema.SetAttribute{Required: true, ElementType: types.Int64Type},
		"override_ip_source":            schema.BoolAttribute{Optional: true},
		"ip_source":                     schema.StringAttribute{Optional: true, MarkdownDescription: "IP source settings encoded as a JSON object."},
		"failover_hosts":                schema.ListAttribute{Optional: true, ElementType: types.StringType},
		"failed_retry_timeout":          schema.Int64Attribute{Optional: true},
		"max_retries":                   schema.Int64Attribute{Optional: true},
		"unknown_resource_mode":         schema.StringAttribute{Optional: true},
		"keys":                          schema.StringAttribute{Optional: true, MarkdownDescription: "Agent public keys encoded as a JSON array."},
		"requires_token_authentication": schema.BoolAttribute{Optional: true},
		"selected_certificate_id":       schema.Int64Attribute{Optional: true},
		"certificate_hash":              schema.StringAttribute{Optional: true, MarkdownDescription: "Certificate hash encoded as a JSON object."},
	}}
}

func (r *agentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *agentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan agentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result agentAPIModel
	if err := r.client.Create(ctx, "agents", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "agent", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *agentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state agentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result agentAPIModel
	if err := r.client.Read(ctx, "agents", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("agent", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *agentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan agentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result agentAPIModel
	if err := r.client.Update(ctx, "agents", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "agent", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *agentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state agentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "agents", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "agent", err)...)
	}
}

func (r *agentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m agentModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) agentAPIModel {
	var sharedSecretIDs []int64
	if !m.SharedSecretIDs.IsNull() && !m.SharedSecretIDs.IsUnknown() {
		diagnostics.Append(m.SharedSecretIDs.ElementsAs(ctx, &sharedSecretIDs, false)...)
	}
	var failoverHosts []string
	if !m.FailoverHosts.IsNull() && !m.FailoverHosts.IsUnknown() {
		diagnostics.Append(m.FailoverHosts.ElementsAs(ctx, &failoverHosts, false)...)
	}
	return agentAPIModel{
		Name: m.Name.ValueString(), Description: m.Description.ValueString(), Hostname: m.Hostname.ValueString(), Port: m.Port.ValueInt64(),
		SharedSecretIDs: sharedSecretIDs, OverrideIPSource: m.OverrideIPSource.ValueBool(), FailoverHosts: failoverHosts,
		FailedRetryTimeout: m.FailedRetryTimeout.ValueInt64(), MaxRetries: m.MaxRetries.ValueInt64(), UnknownResourceMode: m.UnknownResourceMode.ValueString(),
		RequiresTokenAuthentication: m.RequiresTokenAuthentication.ValueBool(), SelectedCertificateID: m.SelectedCertificateID.ValueInt64(),
		IPSource: agentJSONValue(m.IPSource.ValueString(), "ip_source", diagnostics), Keys: agentJSONValue(m.Keys.ValueString(), "keys", diagnostics), CertificateHash: agentJSONValue(m.CertificateHash.ValueString(), "certificate_hash", diagnostics),
	}
}

func (m *agentModel) fromAPI(ctx context.Context, api agentAPIModel, diagnostics *diag.Diagnostics) {
	// Optional agent settings are defaulted by PingAccess. Keep them absent when
	// they were not configured so Create does not produce an inconsistent result.
	configured := func(value interface {
		IsNull() bool
		IsUnknown() bool
	}) bool {
		return !value.IsNull() && !value.IsUnknown()
	}
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	if configured(m.Description) {
		m.Description = types.StringValue(api.Description)
	}
	m.Hostname = types.StringValue(api.Hostname)
	m.Port = types.Int64Value(api.Port)
	setInt64Set(ctx, api.SharedSecretIDs, &m.SharedSecretIDs, diagnostics)
	if configured(m.OverrideIPSource) {
		m.OverrideIPSource = types.BoolValue(api.OverrideIPSource)
	}
	if configured(m.IPSource) && len(api.IPSource) > 0 && string(api.IPSource) != "null" {
		m.IPSource = types.StringValue(string(api.IPSource))
	}
	if configured(m.FailoverHosts) {
		value, diags := types.ListValueFrom(ctx, types.StringType, api.FailoverHosts)
		diagnostics.Append(diags...)
		m.FailoverHosts = value
	}
	if configured(m.FailedRetryTimeout) {
		m.FailedRetryTimeout = types.Int64Value(api.FailedRetryTimeout)
	}
	if configured(m.MaxRetries) {
		m.MaxRetries = types.Int64Value(api.MaxRetries)
	}
	if configured(m.UnknownResourceMode) {
		m.UnknownResourceMode = types.StringValue(api.UnknownResourceMode)
	}
	if configured(m.RequiresTokenAuthentication) {
		m.RequiresTokenAuthentication = types.BoolValue(api.RequiresTokenAuthentication)
	}
	if configured(m.SelectedCertificateID) {
		m.SelectedCertificateID = types.Int64Value(api.SelectedCertificateID)
	}
	if configured(m.Keys) && len(api.Keys) > 0 && string(api.Keys) != "null" {
		m.Keys = types.StringValue(string(api.Keys))
	}
	if configured(m.CertificateHash) && len(api.CertificateHash) > 0 && string(api.CertificateHash) != "null" {
		m.CertificateHash = types.StringValue(string(api.CertificateHash))
	}
}

func agentJSONValue(value, field string, diagnostics *diag.Diagnostics) json.RawMessage {
	if value == "" {
		return nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		diagnostics.AddError("Invalid agent "+field, field+" must contain valid JSON: "+err.Error())
		return nil
	}
	if field == "keys" {
		if _, ok := decoded.([]any); !ok {
			diagnostics.AddError("Invalid agent "+field, field+" must contain a JSON array")
			return nil
		}
	} else if _, ok := decoded.(map[string]any); !ok {
		diagnostics.AddError("Invalid agent "+field, field+" must contain a JSON object")
		return nil
	}
	var raw json.RawMessage
	if err := json.Unmarshal([]byte(value), &raw); err != nil {
		return nil
	}
	return raw
}
