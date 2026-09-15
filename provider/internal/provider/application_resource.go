package provider

import (
	"context"
	"encoding/json"
	"strconv"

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
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*applicationResource)(nil)
	_ resource.ResourceWithConfigure   = (*applicationResource)(nil)
	_ resource.ResourceWithImportState = (*applicationResource)(nil)
)

type applicationResource struct{ client *client.Client }

type identityMappingModel struct {
	Web types.String `tfsdk:"web"`
	API types.String `tfsdk:"api"`
}

type applicationDpopSettingsModel struct {
	OverrideDpopSettings types.Bool   `tfsdk:"override_dpop_settings"`
	DpopType             types.String `tfsdk:"dpop_type"`
	NonceRequired        types.Bool   `tfsdk:"nonce_required"`
	DpopProofLifetime    types.Int64  `tfsdk:"dpop_proof_lifetime"`
}

type applicationExtendedPropertyModel struct {
	Values types.List `tfsdk:"values"`
}

type applicationModel struct {
	ID                              types.String `tfsdk:"id"`
	AccessValidatorID               types.Int64  `tfsdk:"access_validator_id"`
	AgentID                         types.Int64  `tfsdk:"agent_id"`
	ApplicationType                 types.String `tfsdk:"application_type"`
	AuthenticationChallengePolicyID types.String `tfsdk:"authentication_challenge_policy_id"`
	AllowEmptyPathSegments          types.Bool   `tfsdk:"allow_empty_path_segments"`
	CaseSensitivePath               types.Bool   `tfsdk:"case_sensitive_path"`
	ContextRoot                     types.String `tfsdk:"context_root"`
	DefaultAuthType                 types.String `tfsdk:"default_auth_type"`
	DeployReservedResources         types.Bool   `tfsdk:"deploy_reserved_resources"`
	Description                     types.String `tfsdk:"description"`
	Destination                     types.String `tfsdk:"destination"`
	DpopSettings                    types.Object `tfsdk:"dpop_settings"`
	Enabled                         types.Bool   `tfsdk:"enabled"`
	ExtendedProperties              types.Map    `tfsdk:"extended_properties"`
	FallbackPostEncoding            types.String `tfsdk:"fallback_post_encoding"`
	IdentityMappingIDs              types.List   `tfsdk:"identity_mapping_ids"`
	Issuer                          types.String `tfsdk:"issuer"`
	ManualOrderingEnabled           types.Bool   `tfsdk:"manual_ordering_enabled"`
	Name                            types.String `tfsdk:"name"`
	Policy                          types.List   `tfsdk:"policy"`
	Realm                           types.String `tfsdk:"realm"`
	RequireHTTPS                    types.Bool   `tfsdk:"require_https"`
	ResourceOrder                   types.List   `tfsdk:"resource_order"`
	RiskPolicyID                    types.Int64  `tfsdk:"risk_policy_id"`
	SidebandClientID                types.String `tfsdk:"sideband_client_id"`
	SiteID                          types.String `tfsdk:"site_id"`
	SpaSupportEnabled               types.Bool   `tfsdk:"spa_support_enabled"`
	VirtualHostIDs                  types.Set    `tfsdk:"virtual_host_ids"`
	WebSessionID                    types.String `tfsdk:"web_session_id"`
}

type applicationAPIModel struct {
	ID                              json.RawMessage                                `json:"id,omitempty"`
	AccessValidatorID               int64                                          `json:"accessValidatorId"`
	AgentID                         int64                                          `json:"agentId"`
	ApplicationType                 string                                         `json:"applicationType"`
	AuthenticationChallengePolicyID string                                         `json:"authenticationChallengePolicyId,omitempty"`
	AllowEmptyPathSegments          bool                                           `json:"allowEmptyPathSegments"`
	CaseSensitivePath               bool                                           `json:"caseSensitivePath"`
	ContextRoot                     string                                         `json:"contextRoot"`
	DefaultAuthType                 string                                         `json:"defaultAuthType"`
	DeployReservedResources         bool                                           `json:"deployReservedResources"`
	Description                     string                                         `json:"description,omitempty"`
	Destination                     string                                         `json:"destination"`
	DpopSettings                    *applicationDpopSettingsAPIModel               `json:"dpopSettings,omitempty"`
	Enabled                         bool                                           `json:"enabled"`
	ExtendedProperties              map[string]applicationExtendedPropertyAPIModel `json:"extendedProperties,omitempty"`
	FallbackPostEncoding            string                                         `json:"fallbackPostEncoding,omitempty"`
	IdentityMappingIDs              map[string]int64                               `json:"identityMappingIds,omitempty"`
	Issuer                          string                                         `json:"issuer,omitempty"`
	ManualOrderingEnabled           bool                                           `json:"manualOrderingEnabled"`
	Name                            string                                         `json:"name"`
	Policy                          map[string][]policyItemAPIModel                `json:"policy,omitempty"`
	Realm                           string                                         `json:"realm,omitempty"`
	RequireHTTPS                    bool                                           `json:"requireHTTPS"`
	ResourceOrder                   []int64                                        `json:"resourceOrder,omitempty"`
	RiskPolicyID                    int64                                          `json:"riskPolicyId"`
	SidebandClientID                string                                         `json:"sidebandClientId,omitempty"`
	SiteID                          int64                                          `json:"siteId"`
	SpaSupportEnabled               bool                                           `json:"spaSupportEnabled"`
	VirtualHostIDs                  []int64                                        `json:"virtualHostIds"`
	WebSessionID                    int64                                          `json:"webSessionId"`
}

type applicationDpopSettingsAPIModel struct {
	OverrideDpopSettings bool   `json:"overrideDpopSettings"`
	DpopType             string `json:"dpopType"`
	NonceRequired        bool   `json:"nonceRequired"`
	DpopProofLifetime    int64  `json:"dpopProofLifetime"`
}

type applicationExtendedPropertyAPIModel struct {
	Values []string `json:"values"`
}

func applicationDpopSettingsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"override_dpop_settings": types.BoolType,
		"dpop_type":              types.StringType,
		"nonce_required":         types.BoolType,
		"dpop_proof_lifetime":    types.Int64Type,
	}
}

func applicationExtendedPropertyAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{"values": types.ListType{ElemType: types.StringType}}
}

func NewApplicationResource() resource.Resource { return &applicationResource{} }
func (r *applicationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application"
}

func (r *applicationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess application. Legacy v0.11.1 fields are retained and PingAccess 9.1 scalar fields are explicit.", Attributes: map[string]schema.Attribute{
		"id":                                 schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"access_validator_id":                schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"agent_id":                           schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"application_type":                   schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"authentication_challenge_policy_id": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("0"), MarkdownDescription: "PingAccess 9.1 authentication challenge policy ID."},
		"allow_empty_path_segments":          schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"case_sensitive_path":                schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"context_root":                       schema.StringAttribute{Required: true},
		"default_auth_type":                  schema.StringAttribute{Optional: true, Computed: true, DeprecationMessage: "Derived from application_type unless application_type is Dynamic."},
		"deploy_reserved_resources":          schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"description":                        schema.StringAttribute{Optional: true},
		"destination":                        schema.StringAttribute{Required: true},
		"dpop_settings": schema.SingleNestedAttribute{Optional: true, Computed: true, MarkdownDescription: "Application-level DPoP settings. When omitted, PingAccess uses the token provider's DPoP settings.", Attributes: map[string]schema.Attribute{
			"override_dpop_settings": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"dpop_type":              schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("OFF"), MarkdownDescription: "DPoP mode: OFF, ENABLED, or REQUIRED."},
			"nonce_required":         schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"dpop_proof_lifetime":    schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(120)},
		}},
		"enabled": schema.BoolAttribute{Optional: true, Computed: true},
		"extended_properties": schema.MapNestedAttribute{Optional: true, Computed: true, MarkdownDescription: "Application-specific values keyed by globally declared PingAccess extended-property names.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"values": schema.ListAttribute{Required: true, ElementType: types.StringType},
		}}},
		"fallback_post_encoding":  schema.StringAttribute{Optional: true},
		"issuer":                  schema.StringAttribute{Optional: true},
		"manual_ordering_enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"name":                    schema.StringAttribute{Required: true},
		"realm":                   schema.StringAttribute{Optional: true},
		"require_https":           schema.BoolAttribute{Optional: true, Computed: true},
		"resource_order":          schema.ListAttribute{Computed: true, ElementType: types.Int64Type},
		"risk_policy_id":          schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"sideband_client_id":      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), MarkdownDescription: "PingAccess 9.1 sideband client ID; normally used only with Sideband destinations."},
		"site_id":                 schema.StringAttribute{Required: true},
		"spa_support_enabled":     schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"virtual_host_ids":        schema.SetAttribute{Required: true, ElementType: types.StringType},
		"web_session_id":          schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("0")},
	}, Blocks: map[string]schema.Block{
		"identity_mapping_ids": schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{"web": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("0")}, "api": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("0")}}}},
		"policy":               policyBlock(),
	}}
}

func (r *applicationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *applicationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan applicationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result applicationAPIModel
	if err := r.client.Create(ctx, "applications", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "application", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *applicationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state applicationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result applicationAPIModel
	if err := r.client.Read(ctx, "applications", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("application", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *applicationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan applicationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result applicationAPIModel
	if err := r.client.Update(ctx, "applications", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "application", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *applicationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state applicationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "applications", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "application", err)...)
	}
}
func (r *applicationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m applicationModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) applicationAPIModel {
	siteID, err := strconv.ParseInt(m.SiteID.ValueString(), 10, 64)
	if err != nil {
		diagnostics.AddError("Invalid site_id", err.Error())
	}
	webSessionID, err := strconv.ParseInt(m.WebSessionID.ValueString(), 10, 64)
	if err != nil {
		diagnostics.AddError("Invalid web_session_id", err.Error())
	}
	defaultAuth := m.DefaultAuthType.ValueString()
	if defaultAuth == "" {
		if m.ApplicationType.ValueString() == "Dynamic" {
			defaultAuth = "Web"
		} else {
			defaultAuth = m.ApplicationType.ValueString()
		}
	}
	identityMappings := map[string]int64{}
	if !m.IdentityMappingIDs.IsNull() && !m.IdentityMappingIDs.IsUnknown() {
		var values []identityMappingModel
		diagnostics.Append(m.IdentityMappingIDs.ElementsAs(ctx, &values, false)...)
		if len(values) > 0 {
			web, _ := strconv.ParseInt(values[0].Web.ValueString(), 10, 64)
			api, _ := strconv.ParseInt(values[0].API.ValueString(), 10, 64)
			identityMappings["Web"] = web
			identityMappings["API"] = api
		}
	}
	result := applicationAPIModel{AccessValidatorID: m.AccessValidatorID.ValueInt64(), AgentID: m.AgentID.ValueInt64(), ApplicationType: m.ApplicationType.ValueString(), AuthenticationChallengePolicyID: optionalApplicationID(m.AuthenticationChallengePolicyID.ValueString()), AllowEmptyPathSegments: m.AllowEmptyPathSegments.ValueBool(), CaseSensitivePath: m.CaseSensitivePath.ValueBool(), ContextRoot: m.ContextRoot.ValueString(), DefaultAuthType: defaultAuth, DeployReservedResources: m.DeployReservedResources.ValueBool(), Description: m.Description.ValueString(), Destination: m.Destination.ValueString(), Enabled: m.Enabled.ValueBool(), FallbackPostEncoding: m.FallbackPostEncoding.ValueString(), IdentityMappingIDs: identityMappings, Issuer: m.Issuer.ValueString(), ManualOrderingEnabled: m.ManualOrderingEnabled.ValueBool(), Name: m.Name.ValueString(), Policy: policyToAPI(ctx, m.Policy, diagnostics), Realm: m.Realm.ValueString(), RequireHTTPS: m.RequireHTTPS.ValueBool(), RiskPolicyID: m.RiskPolicyID.ValueInt64(), SidebandClientID: optionalApplicationID(m.SidebandClientID.ValueString()), SiteID: siteID, SpaSupportEnabled: m.SpaSupportEnabled.ValueBool(), VirtualHostIDs: stringIDsToInt64(ctx, m.VirtualHostIDs, diagnostics), WebSessionID: webSessionID}
	if !m.DpopSettings.IsNull() && !m.DpopSettings.IsUnknown() {
		var settings applicationDpopSettingsModel
		diagnostics.Append(m.DpopSettings.As(ctx, &settings, basetypes.ObjectAsOptions{})...)
		if !diagnostics.HasError() {
			result.DpopSettings = &applicationDpopSettingsAPIModel{
				OverrideDpopSettings: settings.OverrideDpopSettings.ValueBool(),
				DpopType:             settings.DpopType.ValueString(),
				NonceRequired:        settings.NonceRequired.ValueBool(),
				DpopProofLifetime:    settings.DpopProofLifetime.ValueInt64(),
			}
		}
	}
	if !m.ExtendedProperties.IsNull() && !m.ExtendedProperties.IsUnknown() {
		var properties map[string]applicationExtendedPropertyModel
		diagnostics.Append(m.ExtendedProperties.ElementsAs(ctx, &properties, false)...)
		if !diagnostics.HasError() {
			result.ExtendedProperties = make(map[string]applicationExtendedPropertyAPIModel, len(properties))
			for name, property := range properties {
				var values []string
				diagnostics.Append(property.Values.ElementsAs(ctx, &values, false)...)
				result.ExtendedProperties[name] = applicationExtendedPropertyAPIModel{Values: values}
			}
		}
	}
	return result
}

func optionalApplicationID(value string) string {
	if value == "0" {
		return ""
	}
	return value
}

func (m *applicationModel) fromAPI(ctx context.Context, api applicationAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.AccessValidatorID = types.Int64Value(api.AccessValidatorID)
	m.AgentID = types.Int64Value(api.AgentID)
	m.ApplicationType = types.StringValue(api.ApplicationType)
	if api.AuthenticationChallengePolicyID == "" {
		m.AuthenticationChallengePolicyID = types.StringValue("0")
	} else {
		m.AuthenticationChallengePolicyID = types.StringValue(api.AuthenticationChallengePolicyID)
	}
	m.AllowEmptyPathSegments = types.BoolValue(api.AllowEmptyPathSegments)
	m.CaseSensitivePath = types.BoolValue(api.CaseSensitivePath)
	m.ContextRoot = types.StringValue(api.ContextRoot)
	m.DefaultAuthType = types.StringValue(api.DefaultAuthType)
	m.DeployReservedResources = types.BoolValue(api.DeployReservedResources)
	if api.Description != "" || !m.Description.IsNull() {
		m.Description = types.StringValue(api.Description)
	}
	m.Destination = types.StringValue(api.Destination)
	if api.DpopSettings == nil {
		m.DpopSettings = types.ObjectNull(applicationDpopSettingsAttrTypes())
	} else {
		settings := applicationDpopSettingsModel{
			OverrideDpopSettings: types.BoolValue(api.DpopSettings.OverrideDpopSettings),
			DpopType:             types.StringValue(api.DpopSettings.DpopType),
			NonceRequired:        types.BoolValue(api.DpopSettings.NonceRequired),
			DpopProofLifetime:    types.Int64Value(api.DpopSettings.DpopProofLifetime),
		}
		value, diags := types.ObjectValueFrom(ctx, applicationDpopSettingsAttrTypes(), settings)
		diagnostics.Append(diags...)
		m.DpopSettings = value
	}
	m.Enabled = types.BoolValue(api.Enabled)
	if api.ExtendedProperties == nil {
		m.ExtendedProperties = types.MapNull(types.ObjectType{AttrTypes: applicationExtendedPropertyAttrTypes()})
	} else {
		properties := make(map[string]applicationExtendedPropertyModel, len(api.ExtendedProperties))
		for name, property := range api.ExtendedProperties {
			values, diags := types.ListValueFrom(ctx, types.StringType, property.Values)
			diagnostics.Append(diags...)
			properties[name] = applicationExtendedPropertyModel{Values: values}
		}
		value, diags := types.MapValueFrom(ctx, types.ObjectType{AttrTypes: applicationExtendedPropertyAttrTypes()}, properties)
		diagnostics.Append(diags...)
		m.ExtendedProperties = value
	}
	if !m.FallbackPostEncoding.IsNull() && !m.FallbackPostEncoding.IsUnknown() {
		m.FallbackPostEncoding = types.StringValue(api.FallbackPostEncoding)
	}
	if api.Issuer != "" || !m.Issuer.IsNull() {
		m.Issuer = types.StringValue(api.Issuer)
	}
	m.ManualOrderingEnabled = types.BoolValue(api.ManualOrderingEnabled)
	m.Name = types.StringValue(api.Name)
	if api.Policy != nil || !m.Policy.IsNull() {
		m.Policy = policyFromAPIForState(ctx, m.Policy, api.Policy, diagnostics)
	}
	if api.Realm != "" || !m.Realm.IsNull() {
		m.Realm = types.StringValue(api.Realm)
	}
	m.RequireHTTPS = types.BoolValue(api.RequireHTTPS)
	m.ResourceOrder, _ = types.ListValueFrom(ctx, types.Int64Type, api.ResourceOrder)
	m.RiskPolicyID = types.Int64Value(api.RiskPolicyID)
	if api.SidebandClientID == "" {
		m.SidebandClientID = types.StringValue("")
	} else {
		m.SidebandClientID = types.StringValue(api.SidebandClientID)
	}
	m.SiteID = types.StringValue(strconv.FormatInt(api.SiteID, 10))
	m.SpaSupportEnabled = types.BoolValue(api.SpaSupportEnabled)
	int64IDsToStringSet(ctx, api.VirtualHostIDs, &m.VirtualHostIDs, diagnostics)
	m.WebSessionID = types.StringValue(strconv.FormatInt(api.WebSessionID, 10))
	if !m.IdentityMappingIDs.IsNull() && !m.IdentityMappingIDs.IsUnknown() {
		identityType := types.ObjectType{AttrTypes: map[string]attr.Type{"web": types.StringType, "api": types.StringType}}
		values := []identityMappingModel{{Web: types.StringValue(strconv.FormatInt(api.IdentityMappingIDs["Web"], 10)), API: types.StringValue(strconv.FormatInt(api.IdentityMappingIDs["API"], 10))}}
		m.IdentityMappingIDs, _ = types.ListValueFrom(ctx, identityType, values)
	}
}
