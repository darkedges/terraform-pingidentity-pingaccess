package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var _ provider.Provider = (*pingaccessProvider)(nil)

type pingaccessProvider struct {
	version string
}

type providerModel struct {
	BaseURL            types.String `tfsdk:"base_url"`
	Context            types.String `tfsdk:"context"`
	Username           types.String `tfsdk:"username"`
	Password           types.String `tfsdk:"password"`
	InsecureSkipVerify types.Bool   `tfsdk:"insecure_skip_verify"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &pingaccessProvider{version: version} }
}

func (p *pingaccessProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "pingaccess"
	resp.Version = p.version
}

func (p *pingaccessProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages PingAccess through the PingAccess 9.1 Admin API.",
		Attributes: map[string]schema.Attribute{
			"base_url":             schema.StringAttribute{Optional: true, MarkdownDescription: "Base URL of the PingAccess Admin service. Defaults to `PINGACCESS_BASEURL` or `https://localhost:9000`."},
			"context":              schema.StringAttribute{Optional: true, MarkdownDescription: "Admin API context path. Defaults to `PINGACCESS_CONTEXT` or `/pa-admin-api/v3`."},
			"username":             schema.StringAttribute{Optional: true, MarkdownDescription: "PingAccess administrator username. Defaults to `PINGACCESS_USERNAME` or `Administrator`."},
			"password":             schema.StringAttribute{Optional: true, Sensitive: true, MarkdownDescription: "PingAccess administrator password. Defaults to `PINGACCESS_PASSWORD` or `2Access`."},
			"insecure_skip_verify": schema.BoolAttribute{Optional: true, MarkdownDescription: "Disable TLS certificate verification. This is false by default and should only be enabled for controlled development systems."},
		},
	}
}

func (p *pingaccessProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	baseURL := configuredString(config.BaseURL, "PINGACCESS_BASEURL", "https://localhost:9000")
	contextPath := configuredString(config.Context, "PINGACCESS_CONTEXT", "/pa-admin-api/v3")
	username := configuredString(config.Username, "PINGACCESS_USERNAME", "Administrator")
	password := configuredString(config.Password, "PINGACCESS_PASSWORD", "2Access")
	insecure := !config.InsecureSkipVerify.IsNull() && !config.InsecureSkipVerify.IsUnknown() && config.InsecureSkipVerify.ValueBool()

	apiClient, err := client.New(client.Config{
		BaseURL: baseURL, ContextPath: contextPath, Username: username, Password: password, InsecureSkipVerify: insecure,
	})
	if err != nil {
		resp.Diagnostics.AddError("Invalid PingAccess client configuration", err.Error())
		return
	}
	version, err := apiClient.Version(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to connect to PingAccess", err.Error())
		return
	}
	if strings.TrimSpace(version.Version) == "" {
		resp.Diagnostics.AddWarning("PingAccess returned an empty version", "The provider will continue, but this endpoint does not appear to satisfy the PingAccess Admin API contract.")
	}
	resp.ResourceData = apiClient
	resp.DataSourceData = apiClient
}

func configuredString(value types.String, environment, fallback string) string {
	if !value.IsNull() && !value.IsUnknown() {
		return value.ValueString()
	}
	if fromEnvironment := os.Getenv(environment); fromEnvironment != "" {
		return fromEnvironment
	}
	return fallback
}

func (p *pingaccessProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewSiteResource, NewVirtualHostResource, NewRuleResource, NewAccessTokenValidatorResource, NewApplicationResource, NewApplicationNestedResource, NewWebSessionResource, NewWebSessionManagementResource, NewIdentityMappingResource, NewSiteAuthenticatorResource, NewRiskPolicyResource, NewRejectionHandlerResource, NewNotificationPublisherResource, NewNotificationPublisherActionResource, NewProxyResource, NewRedirectResource, NewAvailabilityProfileResource, NewLoadBalancingStrategyResource, NewTrustedCertificateGroupResource, NewCertificateResource, NewHTTPSListenerResource, NewEngineListenerResource, NewAuthTokenManagementResource, NewOAuthServerResource, NewGlobalUnprotectedResource, NewThirdPartyServiceResource, NewSharedSecretResource, NewAcmeServerResource, NewAcmeAccountResource, NewAcmeCertificateRequestResource, NewAdminReplicaResource, NewAgentResource, NewAuthenticationChallengePolicyResource, NewAuthnReqListResource, NewEngineResource, NewHSMProviderResource, NewPingOneConnectionResource, NewRulesetResource, NewSidebandClientResource, NewLicenseResource, NewUnknownResourcesSettingsResource, NewExtendedPropertiesResource, NewHTTPHostSourceResource, NewHTTPIPSourceResource, NewHTTPProtocolSourceResource, NewStaticOAuthOIDCKeysResource, NewEnvironmentResource, NewHTTPMonitoringResource, NewLogSettingsResource, NewTokenProviderSettingsResource, NewOAuthKeyManagementResource, NewOAuthKeySetResource, NewOIDCProviderResource, NewPingFederateResource, NewPingFederateAccessTokensResource, NewPingFederateAdminResource, NewPingFederateRuntimeResource, NewPingOneAdvancedIdentityCloudResource, NewPingOneCustomersResource, NewNotificationPublisherSettingsResource, NewWebSessionKeySetResource, NewReservedApplicationResource, NewKeyPairPEMExportResource, NewKeyPairPKCS12ExportResource, NewKeyPairCSRResource, NewKeyPairChainCertificateResource, NewKeyPairResource, NewConfigImportResource, NewPingAccessBackupResource, NewEngineRegistrationTokenResource, NewReplicaAdminPromotionResource, NewConfigExportWorkflowResource}
}

func (p *pingaccessProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{NewVersionDataSource, NewDescriptorsDataSource, NewDescriptorDataSource, NewKeyPairsDataSource, NewStaticOAuthOIDCJWKSDataSource, NewEngineStatusDataSource, NewReplicaAdminStatusDataSource, NewConfigExportDataSource, NewConfigWorkflowsDataSource, NewEnvironmentDataSource, NewAdminSessionInfoDataSource, NewAdminSessionCheckDataSource, NewUsersDataSource, NewHTTPMonitoringDataSource, NewLogSettingsDataSource, NewApplicationDefaultsDataSource, NewTokenProviderMetadataDataSource, NewOIDCScopesDataSource, NewOIDCProviderMetadataDataSource, NewPingFederateMetadataDataSource, NewPingFederateRuntimeMetadataDataSource, NewKeyPairKeyAlgorithmsDataSource, NewKeyPairSubjectAlternativeTypesDataSource, NewApplicationResourceMethodsDataSource, NewRulesetElementTypesDataSource, NewRulesetSuccessCriteriaDataSource, NewWebSessionCookieTypesDataSource, NewWebSessionEncryptionAlgorithmsDataSource, NewWebSessionOIDCLoginTypesDataSource, NewWebSessionOIDCScopesDataSource, NewWebSessionRequestPreservationTypesDataSource, NewWebSessionSigningAlgorithmsDataSource, NewWebSessionWebStorageTypesDataSource, NewKeyPairCertificateDataSource, NewKeyPairCSRDataSource, NewCertificateFileDataSource, NewReservedApplicationResourcesDataSource, NewResponseGeneratorDescriptorsDataSource, NewAcmeDefaultServerDataSource, NewAgentCertificatesDataSource, NewEngineCertificatesDataSource, NewNotificationPublisherActionsDataSource, NewApplicationResourceMatchingOrderDataSource, NewApplicationResourceAutoOrderDataSource, NewAgentConfigDataSource, NewEngineConfigDataSource, NewAgentCertificateDataSource, NewEngineCertificateDataSource, NewAdminConfigurationDataSource, NewAdminReplicasDataSource, NewReplicaAdminConfigDataSource, NewApplicationResourcesDataSource, NewAuthBasicDataSource, NewAuthOAuthDataSource, NewAuthOIDCDataSource, NewAuthTokenProviderDataSource, NewAuthWebSessionDataSource, NewAuthTokenKeySetDataSource, NewConfigImportWorkflowsDataSource, NewPingOneAdvancedIdentityCloudMetadataDataSource, NewPingOneCustomersMetadataDataSource, NewPingOneConnectionMetadataDataSource, NewConfigExportWorkflowDataDataSource}
}

func configuredClient(data any, diagnostics *diag.Diagnostics) *client.Client {
	if data == nil {
		// The Framework calls Configure on resources and data sources once before
		// provider configuration has completed, then again with ProviderData.
		return nil
	}
	apiClient, ok := data.(*client.Client)
	if !ok {
		diagnostics.AddError("Unexpected provider configuration", fmt.Sprintf("Expected a PingAccess client, got %T.", data))
		return nil
	}
	return apiClient
}
