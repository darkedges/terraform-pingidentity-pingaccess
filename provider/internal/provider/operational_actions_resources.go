package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

type actionResource struct {
	client                                     *client.Client
	typeName, endpoint, description, operation string
}
type actionModel struct {
	ID     types.String `tfsdk:"id"`
	Result types.String `tfsdk:"result"`
}

var _ resource.Resource = (*actionResource)(nil)
var _ resource.ResourceWithConfigure = (*actionResource)(nil)
var _ resource.ResourceWithImportState = (*actionResource)(nil)

func newActionResource(typeName, endpoint, description, operation string) resource.Resource {
	return &actionResource{typeName: typeName, endpoint: endpoint, description: description, operation: operation}
}
func NewPingAccessBackupResource() resource.Resource {
	return newActionResource("pingaccess_backup", "backup", "Creates a PingAccess local database backup.", "backup")
}
func NewEngineRegistrationTokenResource() resource.Resource {
	return newActionResource("pingaccess_engine_registration_token", "engines/registration/token", "Generates a PingAccess engine registration token.", "generate engine registration token")
}
func NewReplicaAdminPromotionResource() resource.Resource {
	return newActionResource("pingaccess_replica_admin_promotion", "adminConfig/replicaAdmin/promote", "Promotes a PingAccess replica administrator.", "promote replica administrator")
}
func NewConfigExportWorkflowResource() resource.Resource {
	return newActionResource("pingaccess_config_export_workflow", "config/export/workflows", "Starts an asynchronous PingAccess configuration export.", "start configuration export workflow")
}
func (r *actionResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = r.typeName
}
func (r *actionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: r.description, Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "result": schema.StringAttribute{Computed: true, Sensitive: r.typeName == "pingaccess_engine_registration_token"}}}
}
func (r *actionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *actionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan actionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result any
	method := "GET"
	if r.endpoint != "backup" {
		method = "POST"
	}
	if err := r.client.Do(ctx, method, r.endpoint, nil, &result); err != nil {
		resp.Diagnostics.Append(operationError(""+r.operation, r.typeName, err)...)
		return
	}
	encoded, _ := json.Marshal(result)
	plan.ID = types.StringValue(r.typeName)
	plan.Result = types.StringValue(string(encoded))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *actionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state actionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *actionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state actionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *actionResource) Delete(ctx context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
func (r *actionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
