package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*thirdPartyServiceResource)(nil)
	_ resource.ResourceWithConfigure   = (*thirdPartyServiceResource)(nil)
	_ resource.ResourceWithImportState = (*thirdPartyServiceResource)(nil)
)

type thirdPartyServiceResource struct{ client *client.Client }

type thirdPartyServiceModel struct {
	ID                        types.String `tfsdk:"id"`
	Targets                   types.Set    `tfsdk:"targets"`
	Name                      types.String `tfsdk:"name"`
	Secure                    types.Bool   `tfsdk:"secure"`
	TrustedCertificateGroupID types.Int64  `tfsdk:"trusted_certificate_group_id"`
	MaxConnections            types.Int64  `tfsdk:"max_connections"`
	SkipHostnameVerification  types.Bool   `tfsdk:"skip_hostname_verification"`
	ExpectedHostname          types.String `tfsdk:"expected_hostname"`
	AvailabilityProfileID     types.Int64  `tfsdk:"availability_profile_id"`
	LoadBalancingStrategyID   types.Int64  `tfsdk:"load_balancing_strategy_id"`
	UseProxy                  types.Bool   `tfsdk:"use_proxy"`
	HostValue                 types.String `tfsdk:"host_value"`
}

type thirdPartyServiceAPIModel struct {
	ID                        json.RawMessage `json:"id,omitempty"`
	Targets                   []string        `json:"targets"`
	Name                      string          `json:"name"`
	Secure                    bool            `json:"secure"`
	TrustedCertificateGroupID int64           `json:"trustedCertificateGroupId"`
	MaxConnections            int64           `json:"maxConnections"`
	SkipHostnameVerification  bool            `json:"skipHostnameVerification"`
	ExpectedHostname          string          `json:"expectedHostname,omitempty"`
	AvailabilityProfileID     int64           `json:"availabilityProfileId"`
	LoadBalancingStrategyID   int64           `json:"loadBalancingStrategyId"`
	UseProxy                  bool            `json:"useProxy"`
	HostValue                 string          `json:"hostValue,omitempty"`
}

func NewThirdPartyServiceResource() resource.Resource { return &thirdPartyServiceResource{} }

func (r *thirdPartyServiceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_third_party_service"
}

func (r *thirdPartyServiceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess third-party service.", Attributes: map[string]schema.Attribute{
		"id":                           schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"targets":                      schema.SetAttribute{Required: true, ElementType: types.StringType},
		"name":                         schema.StringAttribute{Required: true},
		"secure":                       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"trusted_certificate_group_id": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"max_connections":              schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(-1)},
		"skip_hostname_verification":   schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"expected_hostname":            schema.StringAttribute{Optional: true},
		"availability_profile_id":      schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
		"load_balancing_strategy_id":   schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"use_proxy":                    schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"host_value":                   schema.StringAttribute{Optional: true},
	}}
}

func (r *thirdPartyServiceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *thirdPartyServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan thirdPartyServiceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result thirdPartyServiceAPIModel
	if err := r.client.Create(ctx, "thirdPartyServices", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "third-party service", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *thirdPartyServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state thirdPartyServiceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result thirdPartyServiceAPIModel
	if err := r.client.Read(ctx, "thirdPartyServices", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("third-party service", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *thirdPartyServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan thirdPartyServiceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result thirdPartyServiceAPIModel
	if err := r.client.Update(ctx, "thirdPartyServices", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "third-party service", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *thirdPartyServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state thirdPartyServiceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "thirdPartyServices", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "third-party service", err)...)
	}
}

func (r *thirdPartyServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m thirdPartyServiceModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) thirdPartyServiceAPIModel {
	result := thirdPartyServiceAPIModel{Name: m.Name.ValueString(), Secure: m.Secure.ValueBool(), TrustedCertificateGroupID: m.TrustedCertificateGroupID.ValueInt64(), MaxConnections: m.MaxConnections.ValueInt64(), SkipHostnameVerification: m.SkipHostnameVerification.ValueBool(), ExpectedHostname: m.ExpectedHostname.ValueString(), AvailabilityProfileID: m.AvailabilityProfileID.ValueInt64(), LoadBalancingStrategyID: m.LoadBalancingStrategyID.ValueInt64(), UseProxy: m.UseProxy.ValueBool(), HostValue: m.HostValue.ValueString()}
	if !m.Targets.IsNull() && !m.Targets.IsUnknown() {
		diagnostics.Append(m.Targets.ElementsAs(ctx, &result.Targets, false)...)
	}
	return result
}

func (m *thirdPartyServiceModel) fromAPI(ctx context.Context, api thirdPartyServiceAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Secure = types.BoolValue(api.Secure)
	m.TrustedCertificateGroupID = types.Int64Value(api.TrustedCertificateGroupID)
	m.MaxConnections = types.Int64Value(api.MaxConnections)
	m.SkipHostnameVerification = types.BoolValue(api.SkipHostnameVerification)
	m.ExpectedHostname = types.StringValue(api.ExpectedHostname)
	m.AvailabilityProfileID = types.Int64Value(api.AvailabilityProfileID)
	m.LoadBalancingStrategyID = types.Int64Value(api.LoadBalancingStrategyID)
	m.UseProxy = types.BoolValue(api.UseProxy)
	m.HostValue = types.StringValue(api.HostValue)
	setStringSet(ctx, api.Targets, &m.Targets, diagnostics)
}
