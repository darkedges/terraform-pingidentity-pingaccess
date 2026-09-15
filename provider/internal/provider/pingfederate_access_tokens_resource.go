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

type pingFederateAccessTokensResource struct{ client *client.Client }

type pingFederateAccessTokensModel struct {
	ID                    types.String `tfsdk:"id"`
	AccessValidatorID     types.Int64  `tfsdk:"access_validator_id"`
	Name                  types.String `tfsdk:"name"`
	SubjectAttributeName  types.String `tfsdk:"subject_attribute_name"`
	ClientCredentials     types.List   `tfsdk:"client_credentials"`
	CacheTokens           types.Bool   `tfsdk:"cache_tokens"`
	TokenTimeToLive       types.Int64  `tfsdk:"token_time_to_live_seconds"`
	SendAudience          types.Bool   `tfsdk:"send_audience"`
	UseTokenIntrospection types.Bool   `tfsdk:"use_token_introspection"`
}

type pingFederateAccessTokensAPIModel struct {
	AccessValidatorID     int64                           `json:"accessValidatorId,omitempty"`
	Name                  string                          `json:"name,omitempty"`
	SubjectAttributeName  string                          `json:"subjectAttributeName"`
	ClientCredentials     *oauthClientCredentialsAPIModel `json:"clientCredentials,omitempty"`
	CacheTokens           bool                            `json:"cacheTokens,omitempty"`
	TokenTimeToLive       int64                           `json:"tokenTimeToLiveSeconds,omitempty"`
	SendAudience          bool                            `json:"sendAudience,omitempty"`
	UseTokenIntrospection bool                            `json:"useTokenIntrospection,omitempty"`
}

var (
	_ resource.Resource                = (*pingFederateAccessTokensResource)(nil)
	_ resource.ResourceWithConfigure   = (*pingFederateAccessTokensResource)(nil)
	_ resource.ResourceWithImportState = (*pingFederateAccessTokensResource)(nil)
)

func (r *pingFederateAccessTokensResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_pingfederate_access_tokens"
}

func (r *pingFederateAccessTokensResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	clientSecret := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"value":           schema.StringAttribute{Optional: true, Sensitive: true},
		"encrypted_value": schema.StringAttribute{Optional: true, Computed: true},
	}}}
	credentials := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"client_id":         schema.StringAttribute{Required: true},
		"key_pair_id":       schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"credentials_type":  schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("SECRET")},
		"signing_algorithm": schema.StringAttribute{Optional: true},
	}, Blocks: map[string]schema.Block{"client_secret": clientSecret}}}
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess credentials and settings for PingFederate access-token validation. Client secrets are stored in sensitive state attributes.", Attributes: map[string]schema.Attribute{
		"id":                         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"access_validator_id":        schema.Int64Attribute{Computed: true},
		"name":                       schema.StringAttribute{Computed: true},
		"subject_attribute_name":     schema.StringAttribute{Required: true},
		"cache_tokens":               schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"token_time_to_live_seconds": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(-1)},
		"send_audience":              schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"use_token_introspection":    schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
	}, Blocks: map[string]schema.Block{"client_credentials": credentials}}
}

func (r *pingFederateAccessTokensResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *pingFederateAccessTokensResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pingFederateAccessTokensModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *pingFederateAccessTokensResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pingFederateAccessTokensModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result pingFederateAccessTokensAPIModel
	if err := r.client.Do(ctx, "GET", "pingfederate/accessTokens", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("PingFederate access tokens", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pingFederateAccessTokensResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan pingFederateAccessTokensModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *pingFederateAccessTokensResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "pingfederate/accessTokens", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("reset", "PingFederate access tokens", err)...)
	}
}

func (r *pingFederateAccessTokensResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *pingFederateAccessTokensResource) write(ctx context.Context, model *pingFederateAccessTokensModel, diagnostics *diag.Diagnostics) {
	var body pingFederateAccessTokensAPIModel
	model.toAPI(ctx, &body, diagnostics)
	if diagnostics.HasError() {
		return
	}
	var result pingFederateAccessTokensAPIModel
	if err := r.client.Do(ctx, "PUT", "pingfederate/accessTokens", body, &result); err != nil {
		diagnostics.Append(operationError("update", "PingFederate access tokens", err)...)
		return
	}
	model.fromAPI(ctx, result, diagnostics)
}

func (m *pingFederateAccessTokensModel) toAPI(ctx context.Context, result *pingFederateAccessTokensAPIModel, diagnostics *diag.Diagnostics) {
	result.SubjectAttributeName = m.SubjectAttributeName.ValueString()
	result.CacheTokens = m.CacheTokens.ValueBool()
	result.TokenTimeToLive = m.TokenTimeToLive.ValueInt64()
	result.SendAudience = m.SendAudience.ValueBool()
	result.UseTokenIntrospection = m.UseTokenIntrospection.ValueBool()
	if m.ClientCredentials.IsNull() || m.ClientCredentials.IsUnknown() {
		return
	}
	var values []oauthClientCredentialsModel
	diagnostics.Append(m.ClientCredentials.ElementsAs(ctx, &values, false)...)
	if diagnostics.HasError() || len(values) == 0 {
		return
	}
	v := values[0]
	result.ClientCredentials = &oauthClientCredentialsAPIModel{
		ClientID:         v.ClientID.ValueString(),
		KeyPairID:        v.KeyPairID.ValueInt64(),
		CredentialsType:  v.CredentialsType.ValueString(),
		SigningAlgorithm: v.SigningAlgorithm.ValueString(),
	}
	if !v.ClientSecret.IsNull() && !v.ClientSecret.IsUnknown() {
		var fields []hiddenFieldModel
		diagnostics.Append(v.ClientSecret.ElementsAs(ctx, &fields, false)...)
		if len(fields) > 0 {
			result.ClientCredentials.ClientSecret = &hiddenFieldAPIModel{Value: fields[0].Value.ValueString(), EncryptedValue: fields[0].EncryptedValue.ValueString()}
		}
	}
}

func (m *pingFederateAccessTokensModel) fromAPI(ctx context.Context, api pingFederateAccessTokensAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue("singleton")
	m.AccessValidatorID = types.Int64Value(api.AccessValidatorID)
	m.Name = types.StringValue(api.Name)
	m.SubjectAttributeName = types.StringValue(api.SubjectAttributeName)
	m.CacheTokens = types.BoolValue(api.CacheTokens)
	m.TokenTimeToLive = types.Int64Value(api.TokenTimeToLive)
	m.SendAudience = types.BoolValue(api.SendAudience)
	m.UseTokenIntrospection = types.BoolValue(api.UseTokenIntrospection)
	if api.ClientCredentials == nil {
		m.ClientCredentials = types.ListNull(oauthCredentialsObjectType())
		return
	}
	apiCredentials := api.ClientCredentials
	configuredSecret := ""
	configuredSigningAlgorithm := types.StringNull()
	if !m.ClientCredentials.IsNull() && !m.ClientCredentials.IsUnknown() {
		var existing []oauthClientCredentialsModel
		diagnostics.Append(m.ClientCredentials.ElementsAs(ctx, &existing, false)...)
		if len(existing) > 0 {
			if !existing[0].SigningAlgorithm.IsNull() && !existing[0].SigningAlgorithm.IsUnknown() {
				configuredSigningAlgorithm = existing[0].SigningAlgorithm
			}
			if !existing[0].ClientSecret.IsNull() && !existing[0].ClientSecret.IsUnknown() {
				var fields []hiddenFieldModel
				diagnostics.Append(existing[0].ClientSecret.ElementsAs(ctx, &fields, false)...)
				if len(fields) > 0 && !fields[0].Value.IsNull() && !fields[0].Value.IsUnknown() {
					configuredSecret = fields[0].Value.ValueString()
				}
			}
		}
	}
	signingAlgorithm := configuredSigningAlgorithm
	if apiCredentials.SigningAlgorithm != "" {
		signingAlgorithm = types.StringValue(apiCredentials.SigningAlgorithm)
	}
	credentials := oauthClientCredentialsModel{
		ClientID:         types.StringValue(apiCredentials.ClientID),
		ClientSecret:     types.ListNull(hiddenFieldObjectType()),
		KeyPairID:        types.Int64Value(apiCredentials.KeyPairID),
		CredentialsType:  types.StringValue(apiCredentials.CredentialsType),
		SigningAlgorithm: signingAlgorithm,
	}
	if apiCredentials.ClientSecret != nil {
		secretValue := apiCredentials.ClientSecret.Value
		if secretValue == "" {
			secretValue = configuredSecret
		}
		secret := hiddenFieldModel{Value: types.StringValue(secretValue), EncryptedValue: types.StringNull()}
		if apiCredentials.ClientSecret.EncryptedValue != "" {
			secret.EncryptedValue = types.StringValue(apiCredentials.ClientSecret.EncryptedValue)
		}
		credentials.ClientSecret, _ = types.ListValueFrom(ctx, hiddenFieldObjectType(), []hiddenFieldModel{secret})
	}
	m.ClientCredentials, _ = types.ListValueFrom(ctx, oauthCredentialsObjectType(), []oauthClientCredentialsModel{credentials})
}
