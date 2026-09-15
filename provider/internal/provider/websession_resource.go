package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/attr"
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
	_ resource.Resource                = (*webSessionResource)(nil)
	_ resource.ResourceWithConfigure   = (*webSessionResource)(nil)
	_ resource.ResourceWithImportState = (*webSessionResource)(nil)
)

type webSessionResource struct{ client *client.Client }

type hiddenFieldModel struct {
	Value          types.String `tfsdk:"value"`
	EncryptedValue types.String `tfsdk:"encrypted_value"`
}

type oauthClientCredentialsModel struct {
	ClientID         types.String `tfsdk:"client_id"`
	ClientSecret     types.List   `tfsdk:"client_secret"`
	KeyPairID        types.Int64  `tfsdk:"key_pair_id"`
	CredentialsType  types.String `tfsdk:"credentials_type"`
	SigningAlgorithm types.String `tfsdk:"signing_algorithm"`
}

type webSessionModel struct {
	ID                            types.String `tfsdk:"id"`
	Audience                      types.String `tfsdk:"audience"`
	Name                          types.String `tfsdk:"name"`
	CacheUserAttributes           types.Bool   `tfsdk:"cache_user_attributes"`
	ClientCredentials             types.List   `tfsdk:"client_credentials"`
	CookieDomain                  types.String `tfsdk:"cookie_domain"`
	CookieType                    types.String `tfsdk:"cookie_type"`
	EnableRefreshUser             types.Bool   `tfsdk:"enable_refresh_user"`
	HTTPOnlyCookie                types.Bool   `tfsdk:"http_only_cookie"`
	IdleTimeoutInMinutes          types.Int64  `tfsdk:"idle_timeout_in_minutes"`
	OIDCLoginType                 types.String `tfsdk:"oidc_login_type"`
	PKCEChallengeType             types.String `tfsdk:"pkce_challenge_type"`
	PFSessionStateCacheInSeconds  types.Int64  `tfsdk:"pfsession_state_cache_in_seconds"`
	RefreshUserInfoClaimsInterval types.Int64  `tfsdk:"refresh_user_info_claims_interval"`
	RequestPreservationType       types.String `tfsdk:"request_preservation_type"`
	RequestProfile                types.Bool   `tfsdk:"request_profile"`
	SameSite                      types.String `tfsdk:"same_site"`
	Scopes                        types.Set    `tfsdk:"scopes"`
	SecureCookie                  types.Bool   `tfsdk:"secure_cookie"`
	SendRequestedURLToProvider    types.Bool   `tfsdk:"send_requested_url_to_provider"`
	SessionTimeoutInMinutes       types.Int64  `tfsdk:"session_timeout_in_minutes"`
	ValidateSessionIsAlive        types.Bool   `tfsdk:"validate_session_is_alive"`
	WebStorageType                types.String `tfsdk:"web_storage_type"`
	FailOnUnsupportedPreservation types.Bool   `tfsdk:"fail_on_unsupported_preservation_content_type"`
	MaxLoginRetries               types.Int64  `tfsdk:"max_login_retries"`
	LoginRetryDelay               types.Int64  `tfsdk:"login_retry_delay"`
	EnablePushAuthorization       types.Bool   `tfsdk:"enable_push_authorization"`
	PartitionedCookie             types.Bool   `tfsdk:"partitioned_cookie"`
	ProvideAuthenticationFeedback types.Bool   `tfsdk:"provide_authentication_feedback"`
	PromptParameter               types.Set    `tfsdk:"prompt_parameter"`
	UILocales                     types.Set    `tfsdk:"ui_locales"`
	TypeHeaderValue               types.String `tfsdk:"type_header_value"`
	TimeoutGroovyScript           types.String `tfsdk:"timeout_groovy_script"`
}

type hiddenFieldAPIModel struct {
	Value          string `json:"value,omitempty"`
	EncryptedValue string `json:"encryptedValue,omitempty"`
}

type oauthClientCredentialsAPIModel struct {
	ClientID         string               `json:"clientId"`
	ClientSecret     *hiddenFieldAPIModel `json:"clientSecret,omitempty"`
	KeyPairID        int64                `json:"keyPairId,omitempty"`
	CredentialsType  string               `json:"credentialsType,omitempty"`
	SigningAlgorithm string               `json:"signingAlgorithm,omitempty"`
}

type webSessionAPIModel struct {
	ID                            json.RawMessage                 `json:"id,omitempty"`
	Name                          string                          `json:"name"`
	SecureCookie                  bool                            `json:"secureCookie"`
	HTTPOnlyCookie                bool                            `json:"httpOnlyCookie"`
	SameSite                      string                          `json:"sameSite,omitempty"`
	PromptParameter               []string                        `json:"promptParameter,omitempty"`
	UILocales                     []string                        `json:"uiLocales,omitempty"`
	TypeHeaderValue               string                          `json:"typeHeaderValue,omitempty"`
	CookieType                    string                          `json:"cookieType,omitempty"`
	IdleTimeoutInMinutes          int64                           `json:"idleTimeoutInMinutes"`
	Audience                      string                          `json:"audience"`
	SessionTimeoutInMinutes       int64                           `json:"sessionTimeoutInMinutes"`
	TimeoutGroovyScript           string                          `json:"timeoutGroovyScript,omitempty"`
	OIDCLoginType                 string                          `json:"oidcLoginType,omitempty"`
	PKCEChallengeType             string                          `json:"pkceChallengeType,omitempty"`
	RequestPreservationType       string                          `json:"requestPreservationType,omitempty"`
	WebStorageType                string                          `json:"webStorageType,omitempty"`
	FailOnUnsupportedPreservation bool                            `json:"failOnUnsupportedPreservationContentType"`
	EnablePushAuthorization       bool                            `json:"enablePushAuthorization"`
	ClientCredentials             *oauthClientCredentialsAPIModel `json:"clientCredentials,omitempty"`
	Scopes                        []string                        `json:"scopes"`
	ValidateSessionIsAlive        bool                            `json:"validateSessionIsAlive"`
	CacheUserAttributes           bool                            `json:"cacheUserAttributes"`
	EnableRefreshUser             bool                            `json:"enableRefreshUser"`
	SendRequestedURLToProvider    bool                            `json:"sendRequestedUrlToProvider"`
	RefreshUserInfoClaimsInterval int64                           `json:"refreshUserInfoClaimsInterval"`
	MaxLoginRetries               int64                           `json:"maxLoginRetries"`
	LoginRetryDelay               int64                           `json:"loginRetryDelay"`
	CookieDomain                  string                          `json:"cookieDomain,omitempty"`
	PartitionedCookie             bool                            `json:"partitionedCookie"`
	ProvideAuthenticationFeedback bool                            `json:"provideAuthenticationFeedback"`
}

func NewWebSessionResource() resource.Resource { return &webSessionResource{} }

func (r *webSessionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_websession"
}

func (r *webSessionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	hidden := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"value":           schema.StringAttribute{Optional: true, Sensitive: true},
		"encrypted_value": schema.StringAttribute{Optional: true, Computed: true},
	}}}
	credentials := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"client_id":         schema.StringAttribute{Required: true},
		"key_pair_id":       schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"credentials_type":  schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("SECRET")},
		"signing_algorithm": schema.StringAttribute{Optional: true},
	}, Blocks: map[string]schema.Block{"client_secret": hidden}}}
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess web session.", Attributes: map[string]schema.Attribute{
		"id":       schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"audience": schema.StringAttribute{Required: true}, "name": schema.StringAttribute{Required: true},
		"cache_user_attributes":                         schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"cookie_domain":                                 schema.StringAttribute{Optional: true},
		"cookie_type":                                   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("Encrypted")},
		"enable_refresh_user":                           schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"http_only_cookie":                              schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"idle_timeout_in_minutes":                       schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(60)},
		"oidc_login_type":                               schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("Code")},
		"pkce_challenge_type":                           schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("OFF")},
		"pfsession_state_cache_in_seconds":              schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(60)},
		"refresh_user_info_claims_interval":             schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(60)},
		"request_preservation_type":                     schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("POST")},
		"request_profile":                               schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), DeprecationMessage: "Use scopes instead."},
		"same_site":                                     schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("None")},
		"scopes":                                        schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType},
		"secure_cookie":                                 schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"send_requested_url_to_provider":                schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"session_timeout_in_minutes":                    schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(480)},
		"validate_session_is_alive":                     schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"web_storage_type":                              schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("SessionStorage")},
		"fail_on_unsupported_preservation_content_type": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"max_login_retries":                             schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(-1)},
		"login_retry_delay":                             schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"enable_push_authorization":                     schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"partitioned_cookie":                            schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"provide_authentication_feedback":               schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"prompt_parameter":                              schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType},
		"ui_locales":                                    schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType},
		"type_header_value":                             schema.StringAttribute{Optional: true},
		"timeout_groovy_script":                         schema.StringAttribute{Optional: true},
	}, Blocks: map[string]schema.Block{"client_credentials": credentials}}
}

func (r *webSessionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *webSessionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan webSessionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result webSessionAPIModel
	if err := r.client.Create(ctx, "webSessions", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "web session", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webSessionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state webSessionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result webSessionAPIModel
	if err := r.client.Read(ctx, "webSessions", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("web session", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *webSessionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan webSessionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result webSessionAPIModel
	if err := r.client.Update(ctx, "webSessions", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "web session", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webSessionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state webSessionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "webSessions", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "web session", err)...)
	}
}
func (r *webSessionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m webSessionModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) webSessionAPIModel {
	result := webSessionAPIModel{Name: m.Name.ValueString(), Audience: m.Audience.ValueString(), SecureCookie: m.SecureCookie.ValueBool(), HTTPOnlyCookie: m.HTTPOnlyCookie.ValueBool(), SameSite: m.SameSite.ValueString(), CookieType: m.CookieType.ValueString(), IdleTimeoutInMinutes: m.IdleTimeoutInMinutes.ValueInt64(), SessionTimeoutInMinutes: m.SessionTimeoutInMinutes.ValueInt64(), OIDCLoginType: m.OIDCLoginType.ValueString(), PKCEChallengeType: m.PKCEChallengeType.ValueString(), RequestPreservationType: m.RequestPreservationType.ValueString(), WebStorageType: m.WebStorageType.ValueString(), FailOnUnsupportedPreservation: m.FailOnUnsupportedPreservation.ValueBool(), EnablePushAuthorization: m.EnablePushAuthorization.ValueBool(), ValidateSessionIsAlive: m.ValidateSessionIsAlive.ValueBool(), CacheUserAttributes: m.CacheUserAttributes.ValueBool(), EnableRefreshUser: m.EnableRefreshUser.ValueBool(), SendRequestedURLToProvider: m.SendRequestedURLToProvider.ValueBool(), RefreshUserInfoClaimsInterval: m.RefreshUserInfoClaimsInterval.ValueInt64(), MaxLoginRetries: m.MaxLoginRetries.ValueInt64(), LoginRetryDelay: m.LoginRetryDelay.ValueInt64(), PartitionedCookie: m.PartitionedCookie.ValueBool(), ProvideAuthenticationFeedback: m.ProvideAuthenticationFeedback.ValueBool(), CookieDomain: m.CookieDomain.ValueString(), TypeHeaderValue: m.TypeHeaderValue.ValueString(), TimeoutGroovyScript: m.TimeoutGroovyScript.ValueString(), Scopes: []string{}}
	if !m.Scopes.IsNull() && !m.Scopes.IsUnknown() {
		diagnostics.Append(m.Scopes.ElementsAs(ctx, &result.Scopes, false)...)
	}
	if !m.PromptParameter.IsNull() && !m.PromptParameter.IsUnknown() {
		diagnostics.Append(m.PromptParameter.ElementsAs(ctx, &result.PromptParameter, false)...)
	}
	if !m.UILocales.IsNull() && !m.UILocales.IsUnknown() {
		diagnostics.Append(m.UILocales.ElementsAs(ctx, &result.UILocales, false)...)
	}
	if !m.ClientCredentials.IsNull() && !m.ClientCredentials.IsUnknown() {
		var values []oauthClientCredentialsModel
		diagnostics.Append(m.ClientCredentials.ElementsAs(ctx, &values, false)...)
		if len(values) > 0 {
			v := values[0]
			result.ClientCredentials = &oauthClientCredentialsAPIModel{ClientID: v.ClientID.ValueString(), KeyPairID: v.KeyPairID.ValueInt64(), CredentialsType: v.CredentialsType.ValueString(), SigningAlgorithm: v.SigningAlgorithm.ValueString()}
			if !v.ClientSecret.IsNull() && !v.ClientSecret.IsUnknown() {
				var hs []hiddenFieldModel
				diagnostics.Append(v.ClientSecret.ElementsAs(ctx, &hs, false)...)
				if len(hs) > 0 {
					result.ClientCredentials.ClientSecret = &hiddenFieldAPIModel{Value: hs[0].Value.ValueString(), EncryptedValue: hs[0].EncryptedValue.ValueString()}
				}
			}
		}
	}
	return result
}

func (m *webSessionModel) fromAPI(ctx context.Context, api webSessionAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Audience = types.StringValue(api.Audience)
	m.SecureCookie = types.BoolValue(api.SecureCookie)
	m.HTTPOnlyCookie = types.BoolValue(api.HTTPOnlyCookie)
	m.SameSite = types.StringValue(api.SameSite)
	m.CookieType = types.StringValue(api.CookieType)
	m.IdleTimeoutInMinutes = types.Int64Value(api.IdleTimeoutInMinutes)
	m.SessionTimeoutInMinutes = types.Int64Value(api.SessionTimeoutInMinutes)
	m.OIDCLoginType = types.StringValue(api.OIDCLoginType)
	m.PKCEChallengeType = types.StringValue(api.PKCEChallengeType)
	m.RequestPreservationType = types.StringValue(api.RequestPreservationType)
	m.WebStorageType = types.StringValue(api.WebStorageType)
	m.FailOnUnsupportedPreservation = types.BoolValue(api.FailOnUnsupportedPreservation)
	m.EnablePushAuthorization = types.BoolValue(api.EnablePushAuthorization)
	m.ValidateSessionIsAlive = types.BoolValue(api.ValidateSessionIsAlive)
	m.CacheUserAttributes = types.BoolValue(api.CacheUserAttributes)
	m.EnableRefreshUser = types.BoolValue(api.EnableRefreshUser)
	m.SendRequestedURLToProvider = types.BoolValue(api.SendRequestedURLToProvider)
	m.RefreshUserInfoClaimsInterval = types.Int64Value(api.RefreshUserInfoClaimsInterval)
	m.MaxLoginRetries = types.Int64Value(api.MaxLoginRetries)
	m.LoginRetryDelay = types.Int64Value(api.LoginRetryDelay)
	m.PartitionedCookie = types.BoolValue(api.PartitionedCookie)
	m.ProvideAuthenticationFeedback = types.BoolValue(api.ProvideAuthenticationFeedback)
	if api.CookieDomain != "" || !m.CookieDomain.IsNull() {
		m.CookieDomain = types.StringValue(api.CookieDomain)
	}
	if api.TypeHeaderValue != "" || !m.TypeHeaderValue.IsNull() {
		m.TypeHeaderValue = types.StringValue(api.TypeHeaderValue)
	}
	if api.TimeoutGroovyScript != "" || !m.TimeoutGroovyScript.IsNull() {
		m.TimeoutGroovyScript = types.StringValue(api.TimeoutGroovyScript)
	}
	// Always read the remote scopes so refresh can detect drift. Preserving the
	// configured value here hides scopes that PingAccess actually requests.
	setStringSet(ctx, api.Scopes, &m.Scopes, diagnostics)
	setStringSet(ctx, api.PromptParameter, &m.PromptParameter, diagnostics)
	setStringSet(ctx, api.UILocales, &m.UILocales, diagnostics)
	if api.ClientCredentials != nil {
		h := api.ClientCredentials
		// PingAccess may return only encryptedValue (or omit the secret entirely).
		// Keep a configured plaintext value stable while ensuring computed fields are known.
		configuredSecret := ""
		configuredSigning := types.StringNull()
		if !m.ClientCredentials.IsNull() && !m.ClientCredentials.IsUnknown() {
			var configured []oauthClientCredentialsModel
			diagnostics.Append(m.ClientCredentials.ElementsAs(ctx, &configured, false)...)
			if len(configured) > 0 && !configured[0].ClientSecret.IsNull() && !configured[0].ClientSecret.IsUnknown() {
				var fields []hiddenFieldModel
				diagnostics.Append(configured[0].ClientSecret.ElementsAs(ctx, &fields, false)...)
				if len(fields) > 0 && !fields[0].Value.IsNull() && !fields[0].Value.IsUnknown() {
					configuredSecret = fields[0].Value.ValueString()
				}
			}
			if len(configured) > 0 && !configured[0].SigningAlgorithm.IsNull() && !configured[0].SigningAlgorithm.IsUnknown() {
				configuredSigning = configured[0].SigningAlgorithm
			}
		}
		cm := oauthClientCredentialsModel{ClientID: types.StringValue(h.ClientID), KeyPairID: types.Int64Value(h.KeyPairID), CredentialsType: types.StringValue(h.CredentialsType), SigningAlgorithm: configuredSigning}
		if h.SigningAlgorithm != "" {
			cm.SigningAlgorithm = types.StringValue(h.SigningAlgorithm)
		}
		if h.ClientSecret != nil {
			value := h.ClientSecret.Value
			if value == "" {
				value = configuredSecret
			}
			hm := hiddenFieldModel{Value: types.StringValue(value), EncryptedValue: types.StringNull()}
			if h.ClientSecret.EncryptedValue != "" {
				hm.EncryptedValue = types.StringValue(h.ClientSecret.EncryptedValue)
			}
			cm.ClientSecret, _ = types.ListValueFrom(ctx, hiddenFieldObjectType(), []hiddenFieldModel{hm})
		}
		m.ClientCredentials, _ = types.ListValueFrom(ctx, oauthCredentialsObjectType(), []oauthClientCredentialsModel{cm})
	}
}

func hiddenFieldObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{"value": types.StringType, "encrypted_value": types.StringType}}
}
func oauthCredentialsObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{"client_id": types.StringType, "client_secret": types.ListType{ElemType: hiddenFieldObjectType()}, "key_pair_id": types.Int64Type, "credentials_type": types.StringType, "signing_algorithm": types.StringType}}
}
