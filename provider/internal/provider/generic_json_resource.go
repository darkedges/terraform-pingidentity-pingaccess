package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

// genericJSONResource provides a safe raw-JSON escape hatch for API models
// whose plugin/workflow schemas vary by PingAccess installation. The endpoint
// and Terraform type remain strongly identified while the request body is kept
// lossless for forward compatibility.
type genericJSONResource struct {
	client      *client.Client
	typeName    string
	endpoint    string
	description string
	singleton   bool
}

type genericJSONModel struct {
	ID            types.String `tfsdk:"id"`
	Configuration types.String `tfsdk:"configuration"`
}

var _ resource.Resource = (*genericJSONResource)(nil)
var _ resource.ResourceWithConfigure = (*genericJSONResource)(nil)
var _ resource.ResourceWithImportState = (*genericJSONResource)(nil)

func newGenericJSONResource(typeName, endpoint, description string, singleton bool) resource.Resource {
	return &genericJSONResource{typeName: typeName, endpoint: endpoint, description: description, singleton: singleton}
}

func (r *genericJSONResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = r.typeName
}
func (r *genericJSONResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: r.description, Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"configuration": schema.StringAttribute{Required: true, Sensitive: true, MarkdownDescription: "Complete PingAccess API object encoded as JSON. Marked sensitive because some singleton settings contain client secrets."},
	}}
}
func (r *genericJSONResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *genericJSONResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan genericJSONModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := decodeGenericConfiguration(plan.Configuration.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid API configuration", err.Error())
		return
	}
	var result map[string]any
	method := "POST"
	if r.singleton {
		method = "PUT"
	}
	if err := r.client.Do(ctx, method, r.endpoint, body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", r.typeName, err)...)
		return
	}
	plan.fromAPI(result, r.singleton)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *genericJSONResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state genericJSONModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result map[string]any
	pathValue := r.endpoint
	if !r.singleton {
		pathValue = r.endpoint + "/" + state.ID.ValueString()
	}
	if err := r.client.Do(ctx, "GET", pathValue, nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound(r.typeName, err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, r.singleton)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *genericJSONResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan genericJSONModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := decodeGenericConfiguration(plan.Configuration.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid API configuration", err.Error())
		return
	}
	var result map[string]any
	pathValue := r.endpoint
	if !r.singleton {
		pathValue += "/" + plan.ID.ValueString()
	}
	if err := r.client.Do(ctx, "PUT", pathValue, body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", r.typeName, err)...)
		return
	}
	plan.fromAPI(result, r.singleton)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *genericJSONResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state genericJSONModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	pathValue := r.endpoint
	if !r.singleton {
		pathValue += "/" + state.ID.ValueString()
	}
	if err := r.client.Do(ctx, "DELETE", pathValue, nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", r.typeName, err)...)
	}
}
func (r *genericJSONResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func decodeGenericConfiguration(value string) (map[string]any, error) {
	var result map[string]any
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return nil, fmt.Errorf("configuration must be a JSON object: %w", err)
	}
	if result == nil {
		return nil, fmt.Errorf("configuration must be a JSON object")
	}
	return result, nil
}

func NewExtendedPropertiesResource() resource.Resource {
	return newGenericJSONResource("pingaccess_extended_properties", "extendedProperties", "PingAccess extended property definitions.", true)
}
func NewHTTPHostSourceResource() resource.Resource {
	return newGenericJSONResource("pingaccess_http_host_source", "httpConfig/request/hostSource", "PingAccess HTTP request host source settings.", true)
}
func NewHTTPIPSourceResource() resource.Resource {
	return newGenericJSONResource("pingaccess_http_ip_source", "httpConfig/request/ipSource", "PingAccess HTTP request IP source settings.", true)
}
func NewHTTPProtocolSourceResource() resource.Resource {
	return newGenericJSONResource("pingaccess_http_protocol_source", "httpConfig/request/protocolSource", "PingAccess HTTP request protocol source settings.", true)
}
func NewStaticOAuthOIDCKeysJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_static_oauth_oidc_keys", "keyPairs/oauthOpenIdConnect", "PingAccess static OAuth/OIDC key settings.", true)
}

func NewEnvironmentJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_environment", "environment", "PingAccess environment settings.", true)
}
func NewHTTPMonitoringJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_http_monitoring", "httpConfig/monitoring", "PingAccess HTTP monitoring settings.", true)
}
func NewLogSettingsResource() resource.Resource {
	return newGenericJSONResource("pingaccess_log_settings", "logSettings", "PingAccess logging settings.", true)
}
func NewTokenProviderSettingsJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_token_provider_settings", "tokenProvider/settings", "PingAccess token-provider settings.", true)
}
func NewOAuthKeyManagementJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_oauth_key_management", "oauthKeyManagement", "PingAccess OAuth key-management settings.", true)
}
func NewOAuthKeySetJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_oauth_key_set", "oauthKeyManagement/keySet", "PingAccess OAuth key set.", true)
}
func NewOIDCProviderJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_oidc_provider", "oidc/provider", "PingAccess OpenID Connect provider settings.", true)
}
func NewPingFederateResource() resource.Resource {
	return newGenericJSONResource("pingaccess_pingfederate", "pingfederate", "PingAccess PingFederate settings.", true)
}
func NewPingFederateAccessTokensResource() resource.Resource {
	return &pingFederateAccessTokensResource{}
}
func NewPingFederateAdminJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_pingfederate_admin", "pingfederate/admin", "PingAccess PingFederate administration settings.", true)
}
func NewPingFederateRuntimeJSONResource() resource.Resource {
	return newGenericJSONResource("pingaccess_pingfederate_runtime", "pingfederate/runtime", "PingAccess PingFederate runtime settings.", true)
}
func NewPingOneAdvancedIdentityCloudResource() resource.Resource {
	return newGenericJSONResource("pingaccess_pingone_advanced_identity_cloud", "pingone/advancedIdentityCloud", "PingAccess PingOne Advanced Identity Cloud settings.", true)
}
func NewPingOneCustomersResource() resource.Resource {
	return newGenericJSONResource("pingaccess_pingone_customers", "pingone/customers", "PingAccess PingOne customer settings.", true)
}
func NewNotificationPublisherSettingsResource() resource.Resource {
	return newGenericJSONResource("pingaccess_notification_publisher_settings", "notificationPublishers/settings", "PingAccess notification publisher settings.", true)
}
func NewWebSessionKeySetResource() resource.Resource {
	return newGenericJSONResource("pingaccess_web_session_key_set", "webSessionManagement/keySet", "PingAccess web-session key set.", true)
}
func NewReservedApplicationResource() resource.Resource {
	return newGenericJSONResource("pingaccess_reserved_application", "applications/reserved", "PingAccess reserved application settings.", true)
}
func (m *genericJSONModel) fromAPI(value map[string]any, singleton bool) {
	if singleton {
		m.ID = types.StringValue("singleton")
	} else if raw, ok := value["id"]; ok {
		encoded, _ := json.Marshal(raw)
		m.ID = types.StringValue(apiID(encoded))
	}
	encoded, _ := json.Marshal(value)
	m.Configuration = types.StringValue(string(encoded))
}
