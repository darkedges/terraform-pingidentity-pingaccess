package provider

import (
	"context"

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
	_ resource.Resource                = (*oauthServerResource)(nil)
	_ resource.ResourceWithConfigure   = (*oauthServerResource)(nil)
	_ resource.ResourceWithImportState = (*oauthServerResource)(nil)
)

// oauthServerResource manages PingAccess's singleton OAuth authorization-server
// settings.  The API intentionally remains a singleton even though Terraform
// models it as a resource so that it can participate in state and imports.
type oauthServerResource struct{ client *client.Client }

type oauthServerModel struct {
	ID                      types.String `tfsdk:"id"`
	AuditLevel              types.String `tfsdk:"audit_level"`
	CacheTokens             types.Bool   `tfsdk:"cache_tokens"`
	ClientCredentials       types.List   `tfsdk:"client_credentials"`
	Description             types.String `tfsdk:"description"`
	IntrospectionEndpoint   types.String `tfsdk:"introspection_endpoint"`
	TokenEndpoint           types.String `tfsdk:"token_endpoint"`
	IssuerEndpoint          types.String `tfsdk:"issuer_endpoint"`
	Secure                  types.Bool   `tfsdk:"secure"`
	SendAudience            types.Bool   `tfsdk:"send_audience"`
	SubjectAttributeName    types.String `tfsdk:"subject_attribute_name"`
	Targets                 types.Set    `tfsdk:"targets"`
	TokenTimeToLiveSeconds  types.Int64  `tfsdk:"token_time_to_live_seconds"`
	TrustedCertificateGroup types.Int64  `tfsdk:"trusted_certificate_group_id"`
	UseProxy                types.Bool   `tfsdk:"use_proxy"`
	PrivateKeyJwtAudience   types.String `tfsdk:"private_key_jwt_audience_type"`
	DpopSettings            types.List   `tfsdk:"dpop_settings"`
}

type oauthDpopSettingsModel struct {
	DpopType          types.String `tfsdk:"dpop_type"`
	NonceRequired     types.Bool   `tfsdk:"nonce_required"`
	DpopProofLifetime types.Int64  `tfsdk:"dpop_proof_lifetime"`
}

type oauthServerAPIModel struct {
	Description             string                          `json:"description,omitempty"`
	Targets                 []string                        `json:"targets"`
	AuditLevel              string                          `json:"auditLevel,omitempty"`
	Secure                  bool                            `json:"secure,omitempty"`
	TrustedCertificateGroup int64                           `json:"trustedCertificateGroupId"`
	ClientCredentials       *oauthClientCredentialsAPIModel `json:"clientCredentials,omitempty"`
	CacheTokens             bool                            `json:"cacheTokens,omitempty"`
	TokenTimeToLiveSeconds  int64                           `json:"tokenTimeToLiveSeconds,omitempty"`
	SubjectAttributeName    string                          `json:"subjectAttributeName"`
	IntrospectionEndpoint   string                          `json:"introspectionEndpoint,omitempty"`
	TokenEndpoint           string                          `json:"tokenEndpoint,omitempty"`
	IssuerEndpoint          string                          `json:"issuerEndpoint,omitempty"`
	SendAudience            bool                            `json:"sendAudience,omitempty"`
	PrivateKeyJwtAudience   string                          `json:"privateKeyJwtAudienceType,omitempty"`
	UseProxy                bool                            `json:"useProxy,omitempty"`
	DpopSettings            *oauthDpopSettingsAPIModel      `json:"dpopSettings,omitempty"`
}

type oauthDpopSettingsAPIModel struct {
	DpopType          string `json:"dpopType"`
	NonceRequired     bool   `json:"nonceRequired,omitempty"`
	DpopProofLifetime int64  `json:"dpopProofLifetime,omitempty"`
}

func NewOAuthServerResource() resource.Resource { return &oauthServerResource{} }

func (r *oauthServerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_oauth_server"
}

func (r *oauthServerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	credentials := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"client_id":         schema.StringAttribute{Required: true},
		"key_pair_id":       schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"credentials_type":  schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("SECRET")},
		"signing_algorithm": schema.StringAttribute{Optional: true},
	}, Blocks: map[string]schema.Block{"client_secret": schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"value":           schema.StringAttribute{Optional: true, Sensitive: true},
		"encrypted_value": schema.StringAttribute{Optional: true, Computed: true},
	}}}}}}
	dpop := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"dpop_type":           schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("OFF")},
		"nonce_required":      schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"dpop_proof_lifetime": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(120)},
	}}}
	resp.Schema = schema.Schema{MarkdownDescription: "Manages PingAccess's singleton OAuth authorization-server settings.", Attributes: map[string]schema.Attribute{
		"id":                            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"audit_level":                   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("ON")},
		"cache_tokens":                  schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"description":                   schema.StringAttribute{Optional: true},
		"introspection_endpoint":        schema.StringAttribute{Required: true},
		"token_endpoint":                schema.StringAttribute{Optional: true},
		"issuer_endpoint":               schema.StringAttribute{Optional: true},
		"secure":                        schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"send_audience":                 schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"subject_attribute_name":        schema.StringAttribute{Required: true},
		"targets":                       schema.SetAttribute{Required: true, ElementType: types.StringType},
		"token_time_to_live_seconds":    schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(-1)},
		"trusted_certificate_group_id":  schema.Int64Attribute{Required: true},
		"use_proxy":                     schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"private_key_jwt_audience_type": schema.StringAttribute{Optional: true},
	}, Blocks: map[string]schema.Block{"client_credentials": credentials, "dpop_settings": dpop}}
}

func (r *oauthServerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *oauthServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan oauthServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *oauthServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state oauthServerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result oauthServerAPIModel
	if err := r.client.Do(ctx, "GET", "oauth/authServer", nil, &result); err != nil {
		resp.Diagnostics.Append(operationError("read", "OAuth authorization server", err)...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *oauthServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan oauthServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.update(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *oauthServerResource) update(ctx context.Context, plan *oauthServerModel, diagnostics *diag.Diagnostics) {
	var result oauthServerAPIModel
	if err := r.client.Do(ctx, "PUT", "oauth/authServer", plan.toAPI(ctx, diagnostics), &result); err != nil {
		diagnostics.Append(operationError("update", "OAuth authorization server", err)...)
		return
	}
	plan.fromAPI(ctx, result, diagnostics)
}

func (r *oauthServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "oauth/authServer", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("reset", "OAuth authorization server", err)...)
	}
}

func (r *oauthServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m oauthServerModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) oauthServerAPIModel {
	result := oauthServerAPIModel{Description: m.Description.ValueString(), AuditLevel: m.AuditLevel.ValueString(), Secure: m.Secure.ValueBool(), TrustedCertificateGroup: m.TrustedCertificateGroup.ValueInt64(), CacheTokens: m.CacheTokens.ValueBool(), TokenTimeToLiveSeconds: m.TokenTimeToLiveSeconds.ValueInt64(), SubjectAttributeName: m.SubjectAttributeName.ValueString(), IntrospectionEndpoint: m.IntrospectionEndpoint.ValueString(), TokenEndpoint: m.TokenEndpoint.ValueString(), IssuerEndpoint: m.IssuerEndpoint.ValueString(), SendAudience: m.SendAudience.ValueBool(), PrivateKeyJwtAudience: m.PrivateKeyJwtAudience.ValueString(), UseProxy: m.UseProxy.ValueBool()}
	if !m.Targets.IsNull() && !m.Targets.IsUnknown() {
		diagnostics.Append(m.Targets.ElementsAs(ctx, &result.Targets, false)...)
	}
	if !m.ClientCredentials.IsNull() && !m.ClientCredentials.IsUnknown() {
		var values []oauthClientCredentialsModel
		diagnostics.Append(m.ClientCredentials.ElementsAs(ctx, &values, false)...)
		if len(values) > 0 {
			v := values[0]
			result.ClientCredentials = &oauthClientCredentialsAPIModel{ClientID: v.ClientID.ValueString(), KeyPairID: v.KeyPairID.ValueInt64(), CredentialsType: v.CredentialsType.ValueString(), SigningAlgorithm: v.SigningAlgorithm.ValueString()}
			if !v.ClientSecret.IsNull() && !v.ClientSecret.IsUnknown() {
				var fields []hiddenFieldModel
				diagnostics.Append(v.ClientSecret.ElementsAs(ctx, &fields, false)...)
				if len(fields) > 0 {
					result.ClientCredentials.ClientSecret = &hiddenFieldAPIModel{Value: fields[0].Value.ValueString(), EncryptedValue: fields[0].EncryptedValue.ValueString()}
				}
			}
		}
	}
	if !m.DpopSettings.IsNull() && !m.DpopSettings.IsUnknown() {
		var values []oauthDpopSettingsModel
		diagnostics.Append(m.DpopSettings.ElementsAs(ctx, &values, false)...)
		if len(values) > 0 {
			v := values[0]
			result.DpopSettings = &oauthDpopSettingsAPIModel{DpopType: v.DpopType.ValueString(), NonceRequired: v.NonceRequired.ValueBool(), DpopProofLifetime: v.DpopProofLifetime.ValueInt64()}
		}
	}
	return result
}

func (m *oauthServerModel) fromAPI(ctx context.Context, api oauthServerAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue("oauth_server_settings")
	m.Description = types.StringValue(api.Description)
	m.AuditLevel = types.StringValue(api.AuditLevel)
	m.Secure = types.BoolValue(api.Secure)
	m.TrustedCertificateGroup = types.Int64Value(api.TrustedCertificateGroup)
	m.CacheTokens = types.BoolValue(api.CacheTokens)
	m.TokenTimeToLiveSeconds = types.Int64Value(api.TokenTimeToLiveSeconds)
	m.SubjectAttributeName = types.StringValue(api.SubjectAttributeName)
	m.IntrospectionEndpoint = types.StringValue(api.IntrospectionEndpoint)
	m.TokenEndpoint = types.StringValue(api.TokenEndpoint)
	m.IssuerEndpoint = types.StringValue(api.IssuerEndpoint)
	m.SendAudience = types.BoolValue(api.SendAudience)
	m.PrivateKeyJwtAudience = types.StringValue(api.PrivateKeyJwtAudience)
	m.UseProxy = types.BoolValue(api.UseProxy)
	setStringSet(ctx, api.Targets, &m.Targets, diagnostics)
	if api.ClientCredentials != nil {
		h := api.ClientCredentials
		configuredSecret := ""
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
		}
		cm := oauthClientCredentialsModel{ClientID: types.StringValue(h.ClientID), ClientSecret: types.ListNull(hiddenFieldObjectType()), KeyPairID: types.Int64Value(h.KeyPairID), CredentialsType: types.StringValue(h.CredentialsType), SigningAlgorithm: types.StringValue(h.SigningAlgorithm)}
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
	} else {
		m.ClientCredentials = types.ListNull(oauthCredentialsObjectType())
	}
	if api.DpopSettings != nil {
		v := api.DpopSettings
		value := oauthDpopSettingsModel{DpopType: types.StringValue(v.DpopType), NonceRequired: types.BoolValue(v.NonceRequired), DpopProofLifetime: types.Int64Value(v.DpopProofLifetime)}
		m.DpopSettings, _ = types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{"dpop_type": types.StringType, "nonce_required": types.BoolType, "dpop_proof_lifetime": types.Int64Type}}, []oauthDpopSettingsModel{value})
	} else {
		m.DpopSettings = types.ListNull(types.ObjectType{AttrTypes: map[string]attr.Type{"dpop_type": types.StringType, "nonce_required": types.BoolType, "dpop_proof_lifetime": types.Int64Type}})
	}
}
