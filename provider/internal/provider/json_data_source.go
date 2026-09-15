package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

// jsonDataSource exposes a stable read-only Terraform surface for PingAccess
// endpoints whose payload varies by installation or is primarily metadata.
// The raw JSON escape hatch lets users consume new API fields before a typed
// schema is promoted.
type jsonDataSource struct {
	client      *client.Client
	typeName    string
	endpoint    string
	description string
}

type jsonDataSourceModel struct {
	ID   types.String `tfsdk:"id"`
	Data types.String `tfsdk:"data"`
}

type artifactDataSource struct {
	client      *client.Client
	typeName    string
	pathFormat  string
	method      string
	description string
}

type artifactDataSourceModel struct {
	ID         types.String `tfsdk:"id"`
	ResourceID types.String `tfsdk:"resource_id"`
	Data       types.String `tfsdk:"data"`
}

type agentConfigDataSource struct{ client *client.Client }
type agentConfigDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	AgentID        types.String `tfsdk:"agent_id"`
	SharedSecretID types.String `tfsdk:"shared_secret_id"`
	Data           types.String `tfsdk:"data"`
}

var (
	_ datasource.DataSource              = (*jsonDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*jsonDataSource)(nil)
)

func newJSONDataSource(typeName, endpoint, description string) datasource.DataSource {
	return &jsonDataSource{typeName: typeName, endpoint: endpoint, description: description}
}

func NewEnvironmentDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_environment", "environment", "PingAccess environment metadata.")
}
func NewAdminSessionInfoDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_admin_session_info", "adminSessionInfo", "PingAccess administrator session information.")
}
func NewAdminSessionCheckDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_admin_session_check", "adminSessionInfo/checkOnly", "PingAccess administrator session check.")
}
func NewUsersDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_users", "users", "PingAccess administrator user catalog.")
}
func NewHTTPMonitoringDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_http_monitoring", "httpConfig/monitoring", "PingAccess HTTP monitoring settings.")
}
func NewLogSettingsDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_log_settings", "logSettings", "PingAccess log settings.")
}
func NewApplicationDefaultsDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_application_defaults", "defaults/entities/application", "PingAccess default application entity values.")
}
func NewTokenProviderMetadataDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_token_provider_metadata", "auth/tokenProvider/metadata", "PingAccess token-provider metadata.")
}
func NewOIDCScopesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_oidc_scopes", "auth/oidc/scopes", "PingAccess OIDC scope metadata.")
}
func NewOIDCProviderMetadataDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_oidc_provider_metadata", "oidc/provider/metadata", "PingAccess OIDC provider metadata.")
}
func NewPingFederateMetadataDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_pingfederate_metadata", "pingfederate/metadata", "PingAccess PingFederate integration metadata.")
}
func NewPingFederateRuntimeMetadataDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_pingfederate_runtime_metadata", "pingfederate/runtime/metadata", "PingAccess PingFederate runtime metadata.")
}
func NewAdminConfigurationDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_admin_configuration", "adminConfig", "Read-only PingAccess administrator configuration.")
}
func NewAdminReplicasDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_admin_replicas", "adminConfig/replicaAdmins", "Read-only list of PingAccess replica administrators.")
}
func NewApplicationResourcesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_application_resources", "applications/resources", "All PingAccess application resources.")
}
func NewAuthBasicDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_auth_basic", "auth/basic", "Read-only PingAccess basic administrator authentication settings.")
}
func NewAuthOAuthDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_auth_oauth", "auth/oauth", "Read-only PingAccess OAuth administrator authentication settings.")
}
func NewAuthOIDCDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_auth_oidc", "auth/oidc", "Read-only PingAccess OIDC administrator authentication settings.")
}
func NewAuthTokenProviderDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_auth_token_provider", "auth/tokenProvider", "Read-only PingAccess administrator token-provider settings.")
}
func NewAuthWebSessionDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_auth_web_session", "auth/webSession", "Read-only PingAccess administrator web-session authentication settings.")
}
func NewAuthTokenKeySetDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_auth_token_key_set", "authTokenManagement/keySet", "Read-only PingAccess administrator auth-token key set.")
}
func NewConfigImportWorkflowsDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_config_import_workflows", "config/import/workflows", "Read-only list of PingAccess configuration-import workflows.")
}
func NewPingOneAdvancedIdentityCloudMetadataDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_pingone_advanced_identity_cloud_metadata", "pingone/advancedIdentityCloud/metadata", "PingAccess PingOne Advanced Identity Cloud metadata.")
}
func NewPingOneCustomersMetadataDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_pingone_customers_metadata", "pingone/customers/metadata", "PingAccess PingOne customer metadata.")
}
func NewKeyPairKeyAlgorithmsDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_key_pair_key_algorithms", "keyPairs/keyAlgorithms", "PingAccess key-pair key algorithms.")
}
func NewKeyPairSubjectAlternativeTypesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_key_pair_subject_alternative_types", "keyPairs/subjectAlternativeTypes", "PingAccess key-pair subject alternative-name types.")
}
func NewApplicationResourceMethodsDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_application_resource_methods", "applications/resources/methods", "PingAccess application resource HTTP methods.")
}
func NewRulesetElementTypesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_ruleset_element_types", "rulesets/elementTypes", "PingAccess ruleset element types.")
}
func NewRulesetSuccessCriteriaDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_ruleset_success_criteria", "rulesets/successCriteria", "PingAccess ruleset success criteria.")
}
func NewWebSessionCookieTypesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_web_session_cookie_types", "webSessionManagement/cookieTypes", "PingAccess web-session cookie types.")
}
func NewWebSessionEncryptionAlgorithmsDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_web_session_encryption_algorithms", "webSessionManagement/encryptionAlgorithms", "PingAccess web-session encryption algorithms.")
}
func NewWebSessionOIDCLoginTypesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_web_session_oidc_login_types", "webSessionManagement/oidcLoginTypes", "PingAccess web-session OIDC login types.")
}
func NewWebSessionOIDCScopesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_web_session_oidc_scopes", "webSessionManagement/oidcScopes", "PingAccess web-session OIDC scopes.")
}
func NewWebSessionRequestPreservationTypesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_web_session_request_preservation_types", "webSessionManagement/requestPreservationTypes", "PingAccess web-session request-preservation types.")
}
func NewWebSessionSigningAlgorithmsDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_web_session_signing_algorithms", "webSessionManagement/signingAlgorithms", "PingAccess web-session signing algorithms.")
}
func NewWebSessionWebStorageTypesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_web_session_web_storage_types", "webSessionManagement/webStorageTypes", "PingAccess web-session web-storage types.")
}

func NewKeyPairCertificateDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_key_pair_certificate", pathFormat: "keyPairs/%s/certificate", description: "PEM certificate for a PingAccess key pair."}
}
func NewKeyPairCSRDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_key_pair_csr", pathFormat: "keyPairs/%s/csr", description: "PEM certificate-signing request for a PingAccess key pair."}
}
func NewCertificateFileDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_certificate_file", pathFormat: "certificates/%s/file", description: "Decoded certificate file contents from PingAccess."}
}
func NewReservedApplicationResourcesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_reserved_application_resources", "applications/reserved", "PingAccess reserved application resources.")
}
func NewResponseGeneratorDescriptorsDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_response_generator_descriptors", "applications/resources/responseGenerators/descriptors", "PingAccess application response-generator descriptors.")
}
func NewAcmeDefaultServerDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_acme_default_server", "acme/servers/default", "PingAccess default ACME server.")
}
func NewAgentCertificatesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_agent_certificates", "agents/certificates", "PingAccess agent certificate catalog.")
}
func NewEngineCertificatesDataSource() datasource.DataSource {
	return newJSONDataSource("pingaccess_engine_certificates", "engines/certificates", "PingAccess engine certificate catalog.")
}
func NewNotificationPublisherActionsDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_notification_publisher_actions", pathFormat: "notificationPublishers/%s/actions", description: "Actions exposed by a PingAccess notification publisher."}
}
func NewApplicationResourceMatchingOrderDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_application_resource_matching_order", pathFormat: "applications/%s/resourceMatchingEvaluationOrder", description: "Resource-matching evaluation order for a PingAccess application."}
}
func NewApplicationResourceAutoOrderDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_application_resource_auto_order", pathFormat: "applications/%s/resources/autoOrder", description: "Automatically calculated resource order for a PingAccess application."}
}
func NewAgentConfigDataSource() datasource.DataSource {
	return &agentConfigDataSource{}
}
func NewEngineConfigDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_engine_config", pathFormat: "engines/%s/config", method: http.MethodPost, description: "Engine configuration file returned by PingAccess."}
}
func NewConfigExportWorkflowDataDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_config_export_workflow_data", pathFormat: "config/export/workflows/%s/data", description: "Sensitive JSON configuration export data for a completed PingAccess export workflow."}
}
func NewReplicaAdminConfigDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_replica_admin_config", pathFormat: "adminConfig/replicaAdmins/%s/config", method: http.MethodPost, description: "Sensitive replica configuration file returned by PingAccess."}
}
func NewAgentCertificateDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_agent_certificate", pathFormat: "agents/certificates/%s", description: "Agent certificate returned by PingAccess."}
}
func NewEngineCertificateDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_engine_certificate", pathFormat: "engines/certificates/%s", description: "Engine certificate returned by PingAccess."}
}
func NewPingOneConnectionMetadataDataSource() datasource.DataSource {
	return &artifactDataSource{typeName: "pingaccess_pingone_connection_metadata", pathFormat: "pingone/connections/%s/metadata", description: "Metadata for a PingOne connection."}
}

func (d *jsonDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = d.typeName
}

func (d *jsonDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: d.description, Attributes: map[string]schema.Attribute{
		"id":   schema.StringAttribute{Computed: true},
		"data": schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Raw JSON response from the PingAccess Admin API."},
	}}
}

func (d *jsonDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (d *jsonDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var result any
	if err := d.client.Do(ctx, "GET", d.endpoint, nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to read "+d.typeName, err.Error())
		return
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode "+d.typeName, err.Error())
		return
	}
	state := jsonDataSourceModel{ID: types.StringValue(d.typeName), Data: types.StringValue(string(encoded))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = (*artifactDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*artifactDataSource)(nil)
)

func (d *artifactDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = d.typeName
}

func (d *artifactDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: d.description, Attributes: map[string]schema.Attribute{
		"id":          schema.StringAttribute{Computed: true},
		"resource_id": schema.StringAttribute{Required: true, MarkdownDescription: "PingAccess resource ID."},
		"data":        schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Raw artifact returned by the PingAccess Admin API."},
	}}
}

func (d *artifactDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (d *artifactDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config artifactDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := d.fetch(ctx, config.ResourceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read "+d.typeName, err.Error())
		return
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode "+d.typeName, err.Error())
		return
	}
	state := artifactDataSourceModel{ID: types.StringValue(d.typeName + "/" + config.ResourceID.ValueString()), ResourceID: config.ResourceID, Data: types.StringValue(string(encoded))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (d *artifactDataSource) fetch(ctx context.Context, resourceID string) (any, error) {
	endpoint := fmt.Sprintf(d.pathFormat, url.PathEscape(resourceID))
	method := d.method
	if method == "" {
		method = http.MethodGet
	}
	var result any
	if err := d.client.Do(ctx, method, endpoint, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

var (
	_ datasource.DataSource              = (*agentConfigDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*agentConfigDataSource)(nil)
)

func (d *agentConfigDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "pingaccess_agent_config"
}

func (d *agentConfigDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Agent configuration file returned by PingAccess.", Attributes: map[string]schema.Attribute{
		"id":               schema.StringAttribute{Computed: true},
		"agent_id":         schema.StringAttribute{Required: true},
		"shared_secret_id": schema.StringAttribute{Required: true, Sensitive: true},
		"data":             schema.StringAttribute{Computed: true, Sensitive: true},
	}}
}

func (d *agentConfigDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (d *agentConfigDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config agentConfigDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := fmt.Sprintf("agents/%s/config/%s", url.PathEscape(config.AgentID.ValueString()), url.PathEscape(config.SharedSecretID.ValueString()))
	var result any
	if err := d.client.Do(ctx, "GET", endpoint, nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to read pingaccess_agent_config", err.Error())
		return
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode pingaccess_agent_config", err.Error())
		return
	}
	state := agentConfigDataSourceModel{ID: types.StringValue(config.AgentID.ValueString() + "/" + config.SharedSecretID.ValueString()), AgentID: config.AgentID, SharedSecretID: config.SharedSecretID, Data: types.StringValue(string(encoded))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
