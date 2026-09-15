package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*unknownResourcesSettingsResource)(nil)
	_ resource.ResourceWithConfigure   = (*unknownResourcesSettingsResource)(nil)
	_ resource.ResourceWithImportState = (*unknownResourcesSettingsResource)(nil)
)

type unknownResourcesSettingsResource struct{ client *client.Client }
type unknownResourcesSettingsModel struct {
	ID                   types.String `tfsdk:"id"`
	ErrorStatusCode      types.Int64  `tfsdk:"error_status_code"`
	ErrorTemplateFile    types.String `tfsdk:"error_template_file"`
	ErrorContentType     types.String `tfsdk:"error_content_type"`
	AgentDefaultMode     types.String `tfsdk:"agent_default_mode"`
	AgentDefaultCacheTTL types.Int64  `tfsdk:"agent_default_cache_ttl"`
	AuditLevel           types.String `tfsdk:"audit_level"`
}
type unknownResourcesSettingsAPIModel struct {
	ErrorStatusCode      int64  `json:"errorStatusCode"`
	ErrorTemplateFile    string `json:"errorTemplateFile"`
	ErrorContentType     string `json:"errorContentType"`
	AgentDefaultMode     string `json:"agentDefaultMode"`
	AgentDefaultCacheTTL int64  `json:"agentDefaultCacheTTL"`
	AuditLevel           string `json:"auditLevel,omitempty"`
}

func NewUnknownResourcesSettingsResource() resource.Resource {
	return &unknownResourcesSettingsResource{}
}
func (r *unknownResourcesSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_unknown_resources_settings"
}
func (r *unknownResourcesSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess settings for unknown resources.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "error_status_code": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(404)}, "error_template_file": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("unknown-resource.vm")}, "error_content_type": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("HTML")}, "agent_default_mode": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("DENY")}, "agent_default_cache_ttl": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(300)}, "audit_level": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("OFF")}}}
}
func (r *unknownResourcesSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *unknownResourcesSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan unknownResourcesSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}
func (r *unknownResourcesSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state unknownResourcesSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result unknownResourcesSettingsAPIModel
	if err := r.client.Do(ctx, "GET", "unknownResources/settings", nil, &result); err != nil {
		resp.Diagnostics.Append(operationError("read", "unknown-resource settings", err)...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *unknownResourcesSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan unknownResourcesSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}
func (r *unknownResourcesSettingsResource) update(ctx context.Context, plan *unknownResourcesSettingsModel, diagnostics *diag.Diagnostics) {
	var result unknownResourcesSettingsAPIModel
	if err := r.client.Do(ctx, "PUT", "unknownResources/settings", plan.toAPI(), &result); err != nil {
		diagnostics.Append(operationError("update", "unknown-resource settings", err)...)
		return
	}
	plan.fromAPI(result)
}
func (r *unknownResourcesSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "unknownResources/settings", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("reset", "unknown-resource settings", err)...)
	}
}
func (r *unknownResourcesSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m unknownResourcesSettingsModel) toAPI() unknownResourcesSettingsAPIModel {
	return unknownResourcesSettingsAPIModel{ErrorStatusCode: m.ErrorStatusCode.ValueInt64(), ErrorTemplateFile: m.ErrorTemplateFile.ValueString(), ErrorContentType: m.ErrorContentType.ValueString(), AgentDefaultMode: m.AgentDefaultMode.ValueString(), AgentDefaultCacheTTL: m.AgentDefaultCacheTTL.ValueInt64(), AuditLevel: m.AuditLevel.ValueString()}
}
func (m *unknownResourcesSettingsModel) fromAPI(api unknownResourcesSettingsAPIModel) {
	m.ID = types.StringValue("unknown_resources_settings")
	m.ErrorStatusCode = types.Int64Value(api.ErrorStatusCode)
	m.ErrorTemplateFile = types.StringValue(api.ErrorTemplateFile)
	m.ErrorContentType = types.StringValue(api.ErrorContentType)
	m.AgentDefaultMode = types.StringValue(api.AgentDefaultMode)
	m.AgentDefaultCacheTTL = types.Int64Value(api.AgentDefaultCacheTTL)
	m.AuditLevel = types.StringValue(api.AuditLevel)
}
