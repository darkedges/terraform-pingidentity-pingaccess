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
	_ resource.Resource                = (*siteResource)(nil)
	_ resource.ResourceWithConfigure   = (*siteResource)(nil)
	_ resource.ResourceWithImportState = (*siteResource)(nil)
)

type siteResource struct{ client *client.Client }

type siteModel struct {
	ID                        types.String `tfsdk:"id"`
	AvailabilityProfileID     types.Int64  `tfsdk:"availability_profile_id"`
	ExpectedHostname          types.String `tfsdk:"expected_hostname"`
	KeepAliveTimeout          types.Int64  `tfsdk:"keep_alive_timeout"`
	LoadBalancingStrategyID   types.Int64  `tfsdk:"load_balancing_strategy_id"`
	MaxConnections            types.Int64  `tfsdk:"max_connections"`
	MaxWebSocketConnections   types.Int64  `tfsdk:"max_web_socket_connections"`
	Name                      types.String `tfsdk:"name"`
	Secure                    types.Bool   `tfsdk:"secure"`
	SendPACookie              types.Bool   `tfsdk:"send_pa_cookie"`
	SiteAuthenticatorIDs      types.Set    `tfsdk:"site_authenticator_ids"`
	SkipHostnameVerification  types.Bool   `tfsdk:"skip_hostname_verification"`
	Targets                   types.Set    `tfsdk:"targets"`
	TrustedCertificateGroupID types.Int64  `tfsdk:"trusted_certificate_group_id"`
	UseProxy                  types.Bool   `tfsdk:"use_proxy"`
	UseTargetHostHeader       types.Bool   `tfsdk:"use_target_host_header"`
}

type siteAPIModel struct {
	ID                        json.RawMessage `json:"id,omitempty"`
	AvailabilityProfileID     int64           `json:"availabilityProfileId"`
	ExpectedHostname          string          `json:"expectedHostname,omitempty"`
	KeepAliveTimeout          int64           `json:"keepAliveTimeout"`
	LoadBalancingStrategyID   int64           `json:"loadBalancingStrategyId"`
	MaxConnections            int64           `json:"maxConnections"`
	MaxWebSocketConnections   int64           `json:"maxWebSocketConnections"`
	Name                      string          `json:"name"`
	Secure                    bool            `json:"secure"`
	SendPACookie              bool            `json:"sendPaCookie"`
	SiteAuthenticatorIDs      []int64         `json:"siteAuthenticatorIds"`
	SkipHostnameVerification  bool            `json:"skipHostnameVerification"`
	Targets                   []string        `json:"targets"`
	TrustedCertificateGroupID int64           `json:"trustedCertificateGroupId"`
	UseProxy                  bool            `json:"useProxy"`
	UseTargetHostHeader       bool            `json:"useTargetHostHeader"`
}

func NewSiteResource() resource.Resource { return &siteResource{} }

func (r *siteResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_site"
}

func (r *siteResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess target site.", Attributes: map[string]schema.Attribute{
		"id":                           schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"availability_profile_id":      schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
		"expected_hostname":            schema.StringAttribute{Optional: true},
		"keep_alive_timeout":           schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"load_balancing_strategy_id":   schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"max_connections":              schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(-1)},
		"max_web_socket_connections":   schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(-1)},
		"name":                         schema.StringAttribute{Required: true},
		"secure":                       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"send_pa_cookie":               schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"site_authenticator_ids":       schema.SetAttribute{Optional: true, ElementType: types.Int64Type},
		"skip_hostname_verification":   schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"targets":                      schema.SetAttribute{Required: true, ElementType: types.StringType},
		"trusted_certificate_group_id": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"use_proxy":                    schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"use_target_host_header":       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
	}}
}

func (r *siteResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *siteResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan siteModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result siteAPIModel
	if err := r.client.Create(ctx, "sites", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "site", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *siteResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state siteModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result siteAPIModel
	if err := r.client.Read(ctx, "sites", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("site", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *siteResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan siteModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result siteAPIModel
	if err := r.client.Update(ctx, "sites", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "site", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *siteResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state siteModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "sites", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "site", err)...)
	}
}

func (r *siteResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m siteModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) siteAPIModel {
	var targets []string
	var authenticators []int64
	diagnostics.Append(m.Targets.ElementsAs(ctx, &targets, false)...)
	if !m.SiteAuthenticatorIDs.IsNull() && !m.SiteAuthenticatorIDs.IsUnknown() {
		diagnostics.Append(m.SiteAuthenticatorIDs.ElementsAs(ctx, &authenticators, false)...)
	}
	return siteAPIModel{AvailabilityProfileID: m.AvailabilityProfileID.ValueInt64(), ExpectedHostname: m.ExpectedHostname.ValueString(), KeepAliveTimeout: m.KeepAliveTimeout.ValueInt64(), LoadBalancingStrategyID: m.LoadBalancingStrategyID.ValueInt64(), MaxConnections: m.MaxConnections.ValueInt64(), MaxWebSocketConnections: m.MaxWebSocketConnections.ValueInt64(), Name: m.Name.ValueString(), Secure: m.Secure.ValueBool(), SendPACookie: m.SendPACookie.ValueBool(), SiteAuthenticatorIDs: authenticators, SkipHostnameVerification: m.SkipHostnameVerification.ValueBool(), Targets: targets, TrustedCertificateGroupID: m.TrustedCertificateGroupID.ValueInt64(), UseProxy: m.UseProxy.ValueBool(), UseTargetHostHeader: m.UseTargetHostHeader.ValueBool()}
}

func (m *siteModel) fromAPI(ctx context.Context, api siteAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.AvailabilityProfileID = types.Int64Value(api.AvailabilityProfileID)
	if api.ExpectedHostname != "" || !m.ExpectedHostname.IsNull() {
		m.ExpectedHostname = types.StringValue(api.ExpectedHostname)
	}
	m.KeepAliveTimeout = types.Int64Value(api.KeepAliveTimeout)
	m.LoadBalancingStrategyID = types.Int64Value(api.LoadBalancingStrategyID)
	m.MaxConnections = types.Int64Value(api.MaxConnections)
	m.MaxWebSocketConnections = types.Int64Value(api.MaxWebSocketConnections)
	m.Name = types.StringValue(api.Name)
	m.Secure = types.BoolValue(api.Secure)
	m.SendPACookie = types.BoolValue(api.SendPACookie)
	if len(api.SiteAuthenticatorIDs) > 0 || !m.SiteAuthenticatorIDs.IsNull() {
		setInt64Set(ctx, api.SiteAuthenticatorIDs, &m.SiteAuthenticatorIDs, diagnostics)
	}
	m.SkipHostnameVerification = types.BoolValue(api.SkipHostnameVerification)
	setStringSet(ctx, api.Targets, &m.Targets, diagnostics)
	m.TrustedCertificateGroupID = types.Int64Value(api.TrustedCertificateGroupID)
	m.UseProxy = types.BoolValue(api.UseProxy)
	m.UseTargetHostHeader = types.BoolValue(api.UseTargetHostHeader)
}
