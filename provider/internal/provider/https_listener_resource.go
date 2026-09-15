package provider

import (
	"context"
	"encoding/json"
	"fmt"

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
	_ resource.Resource                = (*httpsListenerResource)(nil)
	_ resource.ResourceWithConfigure   = (*httpsListenerResource)(nil)
	_ resource.ResourceWithImportState = (*httpsListenerResource)(nil)
)

type httpsListenerResource struct{ client *client.Client }
type httpsListenerModel struct {
	ID                        types.String `tfsdk:"id"`
	Name                      types.String `tfsdk:"name"`
	KeyPairID                 types.Int64  `tfsdk:"key_pair_id"`
	UseServerCipherSuiteOrder types.Bool   `tfsdk:"use_server_cipher_suite_order"`
}
type httpsListenerAPIModel struct {
	ID                        json.RawMessage `json:"id,omitempty"`
	Name                      string          `json:"name"`
	KeyPairID                 int64           `json:"keyPairId"`
	UseServerCipherSuiteOrder bool            `json:"useServerCipherSuiteOrder"`
	RestartRequired           bool            `json:"restartRequired"`
}

func NewHTTPSListenerResource() resource.Resource { return &httpsListenerResource{} }
func (r *httpsListenerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_https_listener"
}
func (r *httpsListenerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Manages one of PingAccess's fixed HTTPS listeners. Delete stops tracking the listener.", Attributes: map[string]schema.Attribute{
		"id":                            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":                          schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"key_pair_id":                   schema.Int64Attribute{Required: true},
		"use_server_cipher_suite_order": schema.BoolAttribute{Required: true},
	}}
}
func (r *httpsListenerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *httpsListenerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan httpsListenerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var list struct {
		Items []httpsListenerAPIModel `json:"items"`
	}
	if err := r.client.Do(ctx, "GET", "httpsListeners", nil, &list); err != nil {
		resp.Diagnostics.Append(operationError("list", "HTTPS listeners", err)...)
		return
	}
	for _, item := range list.Items {
		if item.Name == plan.Name.ValueString() {
			plan.ID = types.StringValue(apiID(item.ID))
			r.update(ctx, &plan, &resp.Diagnostics)
			if !resp.Diagnostics.HasError() {
				resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			}
			return
		}
	}
	resp.Diagnostics.AddError("HTTPS listener not found", fmt.Sprintf("PingAccess has no fixed HTTPS listener named %q.", plan.Name.ValueString()))
}
func (r *httpsListenerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state httpsListenerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result httpsListenerAPIModel
	if err := r.client.Read(ctx, "httpsListeners", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("HTTPS listener", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *httpsListenerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan httpsListenerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}
func (r *httpsListenerResource) update(ctx context.Context, plan *httpsListenerModel, diagnostics *diag.Diagnostics) {
	var result httpsListenerAPIModel
	if err := r.client.Update(ctx, "httpsListeners", plan.ID.ValueString(), plan.toAPI(), &result); err != nil {
		diagnostics.Append(operationError("update", "HTTPS listener", err)...)
		return
	}
	plan.fromAPI(result)
}
func (r *httpsListenerResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
func (r *httpsListenerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m httpsListenerModel) toAPI() httpsListenerAPIModel {
	return httpsListenerAPIModel{Name: m.Name.ValueString(), KeyPairID: m.KeyPairID.ValueInt64(), UseServerCipherSuiteOrder: m.UseServerCipherSuiteOrder.ValueBool()}
}
func (m *httpsListenerModel) fromAPI(api httpsListenerAPIModel) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.KeyPairID = types.Int64Value(api.KeyPairID)
	m.UseServerCipherSuiteOrder = types.BoolValue(api.UseServerCipherSuiteOrder)
}
