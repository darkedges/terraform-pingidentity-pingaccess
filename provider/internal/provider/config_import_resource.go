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

var _ resource.Resource = (*configImportResource)(nil)
var _ resource.ResourceWithConfigure = (*configImportResource)(nil)
var _ resource.ResourceWithImportState = (*configImportResource)(nil)

type configImportResource struct{ client *client.Client }
type configImportModel struct {
	ID     types.String `tfsdk:"id"`
	Backup types.String `tfsdk:"backup"`
	Result types.String `tfsdk:"result"`
}

func NewConfigImportResource() resource.Resource { return &configImportResource{} }
func (r *configImportResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_import"
}
func (r *configImportResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Imports a PingAccess JSON configuration backup.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "backup": schema.StringAttribute{Required: true, Sensitive: true, MarkdownDescription: "Complete ExportData payload encoded as JSON."}, "result": schema.StringAttribute{Computed: true}}}
}
func (r *configImportResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *configImportResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan configImportModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}
func (r *configImportResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state configImportModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *configImportResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan configImportModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}
func (r *configImportResource) Delete(ctx context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
func (r *configImportResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (r *configImportResource) apply(ctx context.Context, plan *configImportModel, diagnostics *diag.Diagnostics) {
	var body map[string]any
	if err := json.Unmarshal([]byte(plan.Backup.ValueString()), &body); err != nil {
		diagnostics.AddError("Invalid PingAccess backup", "backup must contain a JSON object: "+err.Error())
		return
	}
	var result map[string]any
	if err := r.client.Do(ctx, "POST", "config/import", body, &result); err != nil {
		diagnostics.AddError("Unable to import PingAccess configuration", err.Error())
		return
	}
	encoded, _ := json.Marshal(result)
	plan.ID = types.StringValue("config_import")
	plan.Result = types.StringValue(string(encoded))
}
