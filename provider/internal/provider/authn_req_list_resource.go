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
	_ resource.Resource                = (*authnReqListResource)(nil)
	_ resource.ResourceWithConfigure   = (*authnReqListResource)(nil)
	_ resource.ResourceWithImportState = (*authnReqListResource)(nil)
)

type authnReqListResource struct{ client *client.Client }

type authnReqListModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	AuthnReqs types.List   `tfsdk:"authn_reqs"`
}

type authnReqListAPIModel struct {
	ID        json.RawMessage `json:"id,omitempty"`
	Name      string          `json:"name"`
	AuthnReqs []string        `json:"authnReqs"`
}

func NewAuthnReqListResource() resource.Resource { return &authnReqListResource{} }

func (r *authnReqListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_authn_req_list"
}

func (r *authnReqListResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess authentication requirements list.", Attributes: map[string]schema.Attribute{
		"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":       schema.StringAttribute{Required: true},
		"authn_reqs": schema.ListAttribute{Required: true, ElementType: types.StringType, MarkdownDescription: "Ordered authentication requirement identifiers."},
	}}
}

func (r *authnReqListResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *authnReqListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan authnReqListModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result authnReqListAPIModel
	if err := r.client.Create(ctx, "authnReqLists", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "authentication requirements list", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *authnReqListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state authnReqListModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result authnReqListAPIModel
	if err := r.client.Read(ctx, "authnReqLists", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("authentication requirements list", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *authnReqListResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan authnReqListModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result authnReqListAPIModel
	if err := r.client.Update(ctx, "authnReqLists", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "authentication requirements list", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *authnReqListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state authnReqListModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "authnReqLists", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "authentication requirements list", err)...)
	}
}

func (r *authnReqListResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m authnReqListModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) authnReqListAPIModel {
	var authnReqs []string
	if !m.AuthnReqs.IsNull() && !m.AuthnReqs.IsUnknown() {
		diagnostics.Append(m.AuthnReqs.ElementsAs(ctx, &authnReqs, false)...)
	}
	return authnReqListAPIModel{Name: m.Name.ValueString(), AuthnReqs: authnReqs}
}

func (m *authnReqListModel) fromAPI(ctx context.Context, api authnReqListAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	value, diags := types.ListValueFrom(ctx, types.StringType, api.AuthnReqs)
	diagnostics.Append(diags...)
	m.AuthnReqs = value
}
