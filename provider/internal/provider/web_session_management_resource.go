package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*webSessionManagementResource)(nil)
	_ resource.ResourceWithConfigure   = (*webSessionManagementResource)(nil)
	_ resource.ResourceWithImportState = (*webSessionManagementResource)(nil)
)

type webSessionManagementResource struct{ client *client.Client }

type webSessionManagementModel struct {
	ID                         types.String `tfsdk:"id"`
	KeyRollEnabled             types.Bool   `tfsdk:"key_roll_enabled"`
	KeyRollPeriodInHours       types.Int64  `tfsdk:"key_roll_period_in_hours"`
	Issuer                     types.String `tfsdk:"issuer"`
	SigningAlgorithm           types.String `tfsdk:"signing_algorithm"`
	CookieName                 types.String `tfsdk:"cookie_name"`
	SessionStateCookieName     types.String `tfsdk:"session_state_cookie_name"`
	LoginStateCookieName       types.String `tfsdk:"login_state_cookie_name"`
	UpdateTokenWindowInSeconds types.Int64  `tfsdk:"update_token_window_in_seconds"`
	EncryptionAlgorithm        types.String `tfsdk:"encryption_algorithm"`
	NonceCookieTTLInMinutes    types.Int64  `tfsdk:"nonce_cookie_time_to_live_in_minutes"`
	NonceSameSite              types.String `tfsdk:"nonce_same_site"`
}

type webSessionManagementAPIModel struct {
	KeyRollEnabled             bool   `json:"keyRollEnabled"`
	KeyRollPeriodInHours       int64  `json:"keyRollPeriodInHours"`
	Issuer                     string `json:"issuer"`
	SigningAlgorithm           string `json:"signingAlgorithm"`
	CookieName                 string `json:"cookieName"`
	SessionStateCookieName     string `json:"sessionStateCookieName"`
	LoginStateCookieName       string `json:"loginStateCookieName"`
	UpdateTokenWindowInSeconds int64  `json:"updateTokenWindowInSeconds"`
	EncryptionAlgorithm        string `json:"encryptionAlgorithm"`
	NonceCookieTTLInMinutes    int64  `json:"nonceCookieTimeToLiveInMinutes"`
	NonceSameSite              string `json:"nonceSameSite"`
}

func NewWebSessionManagementResource() resource.Resource { return &webSessionManagementResource{} }

func (r *webSessionManagementResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_web_session_management"
}

func (r *webSessionManagementResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Manages PingAccess's singleton web-session management settings.", Attributes: map[string]schema.Attribute{
		"id":                                   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"key_roll_enabled":                     schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"key_roll_period_in_hours":             schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(24)},
		"issuer":                               schema.StringAttribute{Optional: true, Computed: true},
		"signing_algorithm":                    schema.StringAttribute{Optional: true, Computed: true},
		"cookie_name":                          schema.StringAttribute{Optional: true, Computed: true},
		"session_state_cookie_name":            schema.StringAttribute{Optional: true, Computed: true},
		"login_state_cookie_name":              schema.StringAttribute{Optional: true, Computed: true},
		"update_token_window_in_seconds":       schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"encryption_algorithm":                 schema.StringAttribute{Optional: true, Computed: true},
		"nonce_cookie_time_to_live_in_minutes": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"nonce_same_site":                      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("Legacy")},
	}}
}

func (r *webSessionManagementResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *webSessionManagementResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan webSessionManagementModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *webSessionManagementResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state webSessionManagementModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result webSessionManagementAPIModel
	if err := r.client.Do(ctx, "GET", "webSessionManagement", nil, &result); err != nil {
		resp.Diagnostics.Append(operationError("read", "web-session management", err)...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *webSessionManagementResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan webSessionManagementModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *webSessionManagementResource) update(ctx context.Context, plan *webSessionManagementModel, diagnostics *diag.Diagnostics) {
	var result webSessionManagementAPIModel
	if err := r.client.Do(ctx, "PUT", "webSessionManagement", plan.toAPI(), &result); err != nil {
		diagnostics.Append(operationError("update", "web-session management", err)...)
		return
	}
	plan.fromAPI(result)
}

func (r *webSessionManagementResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "webSessionManagement", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("reset", "web-session management", err)...)
	}
}

func (r *webSessionManagementResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m webSessionManagementModel) toAPI() webSessionManagementAPIModel {
	return webSessionManagementAPIModel{KeyRollEnabled: m.KeyRollEnabled.ValueBool(), KeyRollPeriodInHours: m.KeyRollPeriodInHours.ValueInt64(), Issuer: m.Issuer.ValueString(), SigningAlgorithm: m.SigningAlgorithm.ValueString(), CookieName: m.CookieName.ValueString(), SessionStateCookieName: m.SessionStateCookieName.ValueString(), LoginStateCookieName: m.LoginStateCookieName.ValueString(), UpdateTokenWindowInSeconds: m.UpdateTokenWindowInSeconds.ValueInt64(), EncryptionAlgorithm: m.EncryptionAlgorithm.ValueString(), NonceCookieTTLInMinutes: m.NonceCookieTTLInMinutes.ValueInt64(), NonceSameSite: m.NonceSameSite.ValueString()}
}

func (m *webSessionManagementModel) fromAPI(api webSessionManagementAPIModel) {
	m.ID = types.StringValue("web_session_management")
	m.KeyRollEnabled = types.BoolValue(api.KeyRollEnabled)
	m.KeyRollPeriodInHours = types.Int64Value(api.KeyRollPeriodInHours)
	m.Issuer = types.StringValue(api.Issuer)
	m.SigningAlgorithm = types.StringValue(api.SigningAlgorithm)
	m.CookieName = types.StringValue(api.CookieName)
	m.SessionStateCookieName = types.StringValue(api.SessionStateCookieName)
	m.LoginStateCookieName = types.StringValue(api.LoginStateCookieName)
	m.UpdateTokenWindowInSeconds = types.Int64Value(api.UpdateTokenWindowInSeconds)
	m.EncryptionAlgorithm = types.StringValue(api.EncryptionAlgorithm)
	m.NonceCookieTTLInMinutes = types.Int64Value(api.NonceCookieTTLInMinutes)
	m.NonceSameSite = types.StringValue(api.NonceSameSite)
}
