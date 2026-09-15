package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*globalUnprotectedResource)(nil)
	_ resource.ResourceWithConfigure   = (*globalUnprotectedResource)(nil)
	_ resource.ResourceWithImportState = (*globalUnprotectedResource)(nil)
)

type globalUnprotectedResource struct{ client *client.Client }

type globalUnprotectedResourceModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	WildcardPath types.String `tfsdk:"wildcard_path"`
	AuditLevel   types.String `tfsdk:"audit_level"`
	Enabled      types.Bool   `tfsdk:"enabled"`
	Description  types.String `tfsdk:"description"`
}

type globalUnprotectedResourceAPIModel struct {
	ID           json.RawMessage `json:"id,omitempty"`
	Name         string          `json:"name"`
	WildcardPath string          `json:"wildcardPath"`
	AuditLevel   string          `json:"auditLevel,omitempty"`
	Enabled      bool            `json:"enabled,omitempty"`
	Description  string          `json:"description,omitempty"`
}

func NewGlobalUnprotectedResource() resource.Resource { return &globalUnprotectedResource{} }

func (r *globalUnprotectedResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_global_unprotected_resource"
}

func (r *globalUnprotectedResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess global unprotected resource.", Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":          schema.StringAttribute{Required: true},
		"wildcard_path": schema.StringAttribute{Required: true},
		"audit_level":   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("ON")},
		"enabled":       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"description":   schema.StringAttribute{Optional: true},
	}}
}

func (r *globalUnprotectedResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *globalUnprotectedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan globalUnprotectedResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result globalUnprotectedResourceAPIModel
	if err := r.client.Create(ctx, "globalUnprotectedResources", plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "global unprotected resource", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *globalUnprotectedResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state globalUnprotectedResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result globalUnprotectedResourceAPIModel
	if err := r.client.Read(ctx, "globalUnprotectedResources", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("global unprotected resource", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *globalUnprotectedResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan globalUnprotectedResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result globalUnprotectedResourceAPIModel
	if err := r.client.Update(ctx, "globalUnprotectedResources", plan.ID.ValueString(), plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "global unprotected resource", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *globalUnprotectedResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state globalUnprotectedResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "globalUnprotectedResources", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "global unprotected resource", err)...)
	}
}

func (r *globalUnprotectedResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m globalUnprotectedResourceModel) toAPI() globalUnprotectedResourceAPIModel {
	return globalUnprotectedResourceAPIModel{Name: m.Name.ValueString(), WildcardPath: m.WildcardPath.ValueString(), AuditLevel: m.AuditLevel.ValueString(), Enabled: m.Enabled.ValueBool(), Description: m.Description.ValueString()}
}

func (m *globalUnprotectedResourceModel) fromAPI(api globalUnprotectedResourceAPIModel) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.WildcardPath = types.StringValue(api.WildcardPath)
	m.AuditLevel = types.StringValue(api.AuditLevel)
	m.Enabled = types.BoolValue(api.Enabled)
	m.Description = types.StringValue(api.Description)
}
