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

type httpMonitoringResource struct{ client *client.Client }
type httpMonitoringModel struct {
	ID         types.String `tfsdk:"id"`
	AuditLevel types.String `tfsdk:"audit_level"`
}

var (
	_ resource.Resource                = (*httpMonitoringResource)(nil)
	_ resource.ResourceWithConfigure   = (*httpMonitoringResource)(nil)
	_ resource.ResourceWithImportState = (*httpMonitoringResource)(nil)
)

func NewHTTPMonitoringResource() resource.Resource { return &httpMonitoringResource{} }

func (r *httpMonitoringResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_http_monitoring"
}

func (r *httpMonitoringResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess HTTP monitoring settings.", Attributes: map[string]schema.Attribute{
		"id":          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"audit_level": schema.StringAttribute{Optional: true},
	}}
}

func (r *httpMonitoringResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *httpMonitoringResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan httpMonitoringModel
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

func (r *httpMonitoringResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state httpMonitoringModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result struct {
		AuditLevel string `json:"auditLevel"`
	}
	if err := r.client.Do(ctx, "GET", "httpConfig/monitoring", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("HTTP monitoring", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.ID = types.StringValue("singleton")
	state.AuditLevel = types.StringValue(result.AuditLevel)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *httpMonitoringResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan httpMonitoringModel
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

func (r *httpMonitoringResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "httpConfig/monitoring", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "HTTP monitoring", err)...)
	}
}

func (r *httpMonitoringResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *httpMonitoringResource) write(ctx context.Context, model *httpMonitoringModel, diagnostics *diag.Diagnostics) {
	body := map[string]any{}
	if !model.AuditLevel.IsNull() && !model.AuditLevel.IsUnknown() {
		body["auditLevel"] = model.AuditLevel.ValueString()
	}
	var result map[string]any
	if err := r.client.Do(ctx, "PUT", "httpConfig/monitoring", body, &result); err != nil {
		diagnostics.Append(operationError("update", "HTTP monitoring", err)...)
		return
	}
	model.ID = types.StringValue("singleton")
	if value, ok := result["auditLevel"].(string); ok {
		model.AuditLevel = types.StringValue(value)
	}
}
