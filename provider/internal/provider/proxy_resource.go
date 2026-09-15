package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*proxyResource)(nil)
	_ resource.ResourceWithConfigure   = (*proxyResource)(nil)
	_ resource.ResourceWithImportState = (*proxyResource)(nil)
)

type proxyResource struct{ client *client.Client }

type proxyModel struct {
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Host                   types.String `tfsdk:"host"`
	Port                   types.Int64  `tfsdk:"port"`
	Description            types.String `tfsdk:"description"`
	RequiresAuthentication types.Bool   `tfsdk:"requires_authentication"`
	Username               types.String `tfsdk:"username"`
	Password               types.String `tfsdk:"password"`
}

type proxyAPIModel struct {
	ID                     json.RawMessage      `json:"id,omitempty"`
	Name                   string               `json:"name"`
	Host                   string               `json:"host"`
	Port                   int64                `json:"port"`
	Description            string               `json:"description,omitempty"`
	RequiresAuthentication bool                 `json:"requiresAuthentication"`
	Username               string               `json:"username,omitempty"`
	Password               *hiddenFieldAPIModel `json:"password,omitempty"`
}

func NewProxyResource() resource.Resource { return &proxyResource{} }

func (r *proxyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_proxy"
}

func (r *proxyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess HTTP client proxy.", Attributes: map[string]schema.Attribute{
		"id":                      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":                    schema.StringAttribute{Required: true},
		"host":                    schema.StringAttribute{Required: true},
		"port":                    schema.Int64Attribute{Required: true},
		"description":             schema.StringAttribute{Optional: true},
		"requires_authentication": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"username":                schema.StringAttribute{Optional: true},
		"password":                schema.StringAttribute{Optional: true, Sensitive: true},
	}}
}

func (r *proxyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *proxyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan proxyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result proxyAPIModel
	if err := r.client.Create(ctx, "proxies", plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "proxy", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *proxyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state proxyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result proxyAPIModel
	if err := r.client.Read(ctx, "proxies", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("proxy", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *proxyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan proxyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result proxyAPIModel
	if err := r.client.Update(ctx, "proxies", plan.ID.ValueString(), plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "proxy", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *proxyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state proxyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "proxies", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "proxy", err)...)
	}
}

func (r *proxyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m proxyModel) toAPI() proxyAPIModel {
	result := proxyAPIModel{Name: m.Name.ValueString(), Host: m.Host.ValueString(), Port: m.Port.ValueInt64(), Description: m.Description.ValueString(), RequiresAuthentication: m.RequiresAuthentication.ValueBool(), Username: m.Username.ValueString()}
	if !m.Password.IsNull() && !m.Password.IsUnknown() {
		result.Password = &hiddenFieldAPIModel{Value: m.Password.ValueString()}
	}
	return result
}

func (m *proxyModel) fromAPI(api proxyAPIModel) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Host = types.StringValue(api.Host)
	m.Port = types.Int64Value(api.Port)
	m.Description = types.StringValue(api.Description)
	m.RequiresAuthentication = types.BoolValue(api.RequiresAuthentication)
	m.Username = types.StringValue(api.Username)
	if api.Password != nil && api.Password.Value != "" {
		m.Password = types.StringValue(api.Password.Value)
	}
}
