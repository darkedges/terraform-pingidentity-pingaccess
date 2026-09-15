package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*virtualHostResource)(nil)
	_ resource.ResourceWithConfigure   = (*virtualHostResource)(nil)
	_ resource.ResourceWithImportState = (*virtualHostResource)(nil)
)

type virtualHostResource struct{ client *client.Client }

type virtualHostModel struct {
	ID                        types.String `tfsdk:"id"`
	AgentResourceCacheTTL     types.Int64  `tfsdk:"agent_resource_cache_ttl"`
	Host                      types.String `tfsdk:"host"`
	KeyPairID                 types.Int64  `tfsdk:"key_pair_id"`
	Port                      types.Int64  `tfsdk:"port"`
	TrustedCertificateGroupID types.Int64  `tfsdk:"trusted_certificate_group_id"`
}

type virtualHostAPIModel struct {
	ID                        json.RawMessage `json:"id,omitempty"`
	AgentResourceCacheTTL     int64           `json:"agentResourceCacheTTL"`
	Host                      string          `json:"host"`
	KeyPairID                 int64           `json:"keyPairId"`
	Port                      int64           `json:"port"`
	TrustedCertificateGroupID int64           `json:"trustedCertificateGroupId"`
}

func NewVirtualHostResource() resource.Resource { return &virtualHostResource{} }

func (r *virtualHostResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_virtualhost"
}

func (r *virtualHostResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess virtual host.", Attributes: map[string]schema.Attribute{
		"id":                           schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"agent_resource_cache_ttl":     schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"host":                         schema.StringAttribute{Required: true},
		"key_pair_id":                  schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"port":                         schema.Int64Attribute{Required: true},
		"trusted_certificate_group_id": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
	}}
}

func (r *virtualHostResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *virtualHostResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan virtualHostModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI()
	var result virtualHostAPIModel
	if err := r.client.Create(ctx, "virtualhosts", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "virtual host", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *virtualHostResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state virtualHostModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result virtualHostAPIModel
	if err := r.client.Read(ctx, "virtualhosts", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("virtual host", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *virtualHostResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan virtualHostModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result virtualHostAPIModel
	if err := r.client.Update(ctx, "virtualhosts", plan.ID.ValueString(), plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "virtual host", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *virtualHostResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state virtualHostModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "virtualhosts", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "virtual host", err)...)
	}
}

func (r *virtualHostResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m virtualHostModel) toAPI() virtualHostAPIModel {
	return virtualHostAPIModel{AgentResourceCacheTTL: m.AgentResourceCacheTTL.ValueInt64(), Host: m.Host.ValueString(), KeyPairID: m.KeyPairID.ValueInt64(), Port: m.Port.ValueInt64(), TrustedCertificateGroupID: m.TrustedCertificateGroupID.ValueInt64()}
}

func (m *virtualHostModel) fromAPI(api virtualHostAPIModel) {
	m.ID = types.StringValue(apiID(api.ID))
	m.AgentResourceCacheTTL = types.Int64Value(api.AgentResourceCacheTTL)
	m.Host = types.StringValue(api.Host)
	m.KeyPairID = types.Int64Value(api.KeyPairID)
	m.Port = types.Int64Value(api.Port)
	m.TrustedCertificateGroupID = types.Int64Value(api.TrustedCertificateGroupID)
}
