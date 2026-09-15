# PingAccess 9.1 Terraform provider

This directory contains the compatibility-first replacement for
`iwarapter/pingaccess`. It uses Terraform Plugin Framework and a small REST
client whose request and response models are owned by each Terraform resource.
That separation lets `api.json` evolve without allowing generated client model
changes to silently alter Terraform state.

## Schema documentation

The generated [Terraform schema reference](SCHEMA.md) lists every registered
resource and data source, including nested fields, types and schema flags.
Regenerate it after schema changes with `make provider-docs` from the repository
root; `make provider-docs-check` fails if it is stale. Generation requires Go,
but no running PingAccess instance or Terraform credentials.

The endpoint overview below and [API coverage audit](API_COVERAGE.md) are
maintained separately: schema generation does not revalidate live API coverage.

## Implemented

| Terraform type | PingAccess endpoint | Compatibility status |
| --- | --- | --- |
| `pingaccess_site` | `/sites` | v0.11.1 attribute names and defaults |
| `pingaccess_virtualhost` | `/virtualhosts` | v0.11.1 attribute names and defaults |
| `pingaccess_rule` | `/rules` | v0.11.1 JSON-string configuration |
| `pingaccess_access_token_validator` | `/accessTokenValidators` | HCL object and legacy JSON string configuration |
| `pingaccess_application` | `/applications` | Legacy blocks, PingAccess 9.1 scalars, DPoP settings, and extended properties |
| `pingaccess_application_resource` | `/applications/{id}/resources` | Nested CRUD and composite import ID |
| `pingaccess_websession` | `/webSessions` | Legacy fields plus PingAccess 9.1 session controls and OAuth credentials |
| `pingaccess_web_session_management` | `/webSessionManagement` | Singleton cookie and session-management settings |
| `pingaccess_identity_mapping` | `/identityMappings` | Legacy fields and JSON-string configuration |
| `pingaccess_site_authenticator` | `/siteAuthenticators` | Plugin class, name, and JSON configuration |
| `pingaccess_risk_policy` | `/riskPolicies` | Risk policy plugin and JSON configuration |
| `pingaccess_rejection_handler` | `/rejectionHandlers` | Rejection handler plugin and JSON configuration |
| `pingaccess_shared_secret` | `/sharedSecrets` | Concealed shared secret lifecycle |
| `pingaccess_acme_server` | `/acme/servers` | Typed name/URL with sensitive JSON ACME accounts |
| `pingaccess_acme_account` | `/acme/servers/{id}/accounts` | Nested ACME account lifecycle with JSON payload |
| `pingaccess_acme_certificate_request` | `/acme/servers/{id}/accounts/{account_id}/certificateRequests` | Nested ACME certificate-request lifecycle |
| `pingaccess_admin_replica` | `/adminConfig/replicaAdmins` | Typed replica settings with JSON key/hash payloads |
| `pingaccess_agent` | `/agents` | Typed agent fields with JSON escape hatches for IP source, keys, and certificate hash |
| `pingaccess_authentication_challenge_policy` | `/authenticationChallengePolicies` | Typed identity fields with JSON challenge chain and response payloads |
| `pingaccess_authn_req_list` | `/authnReqLists` | Typed name and ordered authentication requirements |
| `pingaccess_engine` | `/engines` | Typed engine settings with JSON key/hash payloads |
| `pingaccess_hsm_provider` | `/hsmProviders` | Typed plugin class/name with JSON configuration |
| `pingaccess_pingone_connection` | `/pingone/connections` | Typed TLS/proxy settings with sensitive credential |
| `pingaccess_ruleset` | `/rulesets` | Typed ruleset criteria, element type, and ordered policy IDs |
| `pingaccess_sideband_client` | `/sidebandClients` | Typed name/description with sensitive JSON credentials |
| `pingaccess_license` | `/license` | Typed singleton license metadata |
| `pingaccess_unknown_resources_settings` | `/unknownResources/settings` | Singleton unknown-resource handling settings |
| `pingaccess_extended_properties` | `/extendedProperties` | Singleton extended-property definitions (JSON) |
| `pingaccess_http_host_source` | `/httpConfig/request/hostSource` | Singleton request host source settings (JSON) |
| `pingaccess_http_ip_source` | `/httpConfig/request/ipSource` | Singleton request IP source settings (JSON) |
| `pingaccess_http_protocol_source` | `/httpConfig/request/protocolSource` | Singleton request protocol source settings (JSON) |
| `pingaccess_descriptors` | Descriptor catalog endpoint | Read-only plugin descriptor catalog and item count |
| `pingaccess_descriptor` | `{descriptor_endpoint}/{type}` | Read-only plugin descriptor by type (raw JSON) |
| `pingaccess_key_pairs` | `/keyPairs` | Read-only key-pair inventory with optional filtering |
| `pingaccess_key_pair` | `/keyPairs/generate`, `/keyPairs/import` | Key-pair generation or PKCS#12/PEM import lifecycle |
| `pingaccess_key_pair_pem_export` | `/keyPairs/{id}/pem` | Password-protected PEM export action |
| `pingaccess_key_pair_pkcs12_export` | `/keyPairs/{id}/pkcs12` | Password-protected PKCS#12 export action |
| `pingaccess_key_pair_csr_response` | `/keyPairs/{id}/csr` | Signed CSR response import lifecycle |
| `pingaccess_key_pair_chain_certificate` | `/keyPairs/{id}/chainCertificates/{chain_id}` | Import-only chain certificate removal |
| `pingaccess_static_oauth_oidc_keys` | `/keyPairs/oauthOpenIdConnect` | Typed static OAuth/OIDC enabled flag with JSON algorithm configuration |
| `pingaccess_environment` | `/environment` | Typed singleton environment name |
| `pingaccess_http_monitoring` | `/httpConfig/monitoring` | Typed singleton HTTP monitoring settings |
| `pingaccess_log_settings` | `/logSettings` | Singleton logging settings (JSON) |
| `pingaccess_token_provider_settings` | `/tokenProvider/settings` | Typed token-provider selection settings |
| `pingaccess_oauth_key_management` | `/oauthKeyManagement` | Typed singleton OAuth key-management settings |
| `pingaccess_oauth_key_set` | `/oauthKeyManagement/keySet` | Typed encrypted OAuth key set |
| `pingaccess_oidc_provider` | `/oidc/provider` | Typed OpenID Connect provider settings with JSON plugin/query blocks |
| `pingaccess_pingfederate` | `/pingfederate` | Singleton PingFederate settings (JSON) |
| `pingaccess_pingfederate_access_tokens` | `/pingfederate/accessTokens` | Singleton PingFederate access-token settings (JSON) |
| `pingaccess_pingfederate_admin` | `/pingfederate/admin` | Typed PingFederate administration settings with JSON OAuth authentication block |
| `pingaccess_pingfederate_runtime` | `/pingfederate/runtime` | Typed PingFederate runtime settings with JSON application block |
| `pingaccess_pingone_advanced_identity_cloud` | `/pingone/advancedIdentityCloud` | Singleton PingOne Advanced Identity Cloud settings (JSON) |
| `pingaccess_pingone_customers` | `/pingone/customers` | Singleton PingOne customer settings (JSON) |
| `pingaccess_notification_publisher_settings` | `/notificationPublishers/settings` | Singleton notification publisher settings (JSON) |
| `pingaccess_web_session_key_set` | `/webSessionManagement/keySet` | Singleton web-session key set (JSON) |
| `pingaccess_static_oauth_oidc_jwks` | `/keyPairs/oauthOpenIdConnect/JWKS` | Read-only public JWKS data source |
| `pingaccess_engine_status` | `/engines/status` | Read-only engine clustering health |
| `pingaccess_replica_admin_status` | `/adminConfig/replicaAdmin/status` | Read-only replica replication status |
| `pingaccess_config_export` | `/config/export` | Read-only JSON configuration export |
| `pingaccess_config_import` | `/config/import` | Explicit JSON configuration import |
| `pingaccess_backup` | `/backup` | Explicit local database backup action |
| `pingaccess_engine_registration_token` | `/engines/registration/token` | Explicit engine registration-token action |
| `pingaccess_replica_admin_promotion` | `/adminConfig/replicaAdmin/promote` | Explicit replica promotion action |
| `pingaccess_config_export_workflow` | `/config/export/workflows` | Explicit asynchronous export workflow action |
| `pingaccess_config_workflows` | `/config/*/workflows` | Read-only pending workflow status |
| `pingaccess_config_export_workflow_data` | `/config/export/workflows/{id}/data` | Read-only sensitive JSON export payload |
| `pingaccess_notification_publisher` | `/notificationPublishers` | Notification publisher plugin and JSON configuration |
| `pingaccess_proxy` | `/proxies` | HTTP client proxy and concealed credentials |
| `pingaccess_redirect` | `/redirects` | Source/target host redirects |
| `pingaccess_availability_profile` | `/highAvailability/availabilityProfiles` | Legacy fields and JSON-string configuration |
| `pingaccess_load_balancing_strategy` | `/highAvailability/loadBalancingStrategies` | Legacy fields and JSON-string configuration |
| `pingaccess_trusted_certificate_group` | `/trustedCertificateGroups` | Certificate ID membership and revocation settings |
| `pingaccess_certificate` | `/certificates` | Base64 X.509 import and certificate metadata |
| `pingaccess_https_listener` | `/httpsListeners` | Fixed-listener lookup and update; delete is state-only |
| `pingaccess_engine_listener` | `/engineListeners` | Engine listener CRUD |
| `pingaccess_auth_token_management` | `/authTokenManagement` | Singleton auth-token settings; delete resets defaults |
| `pingaccess_oauth_server` | `/oauth/authServer` | Singleton OAuth authorization-server settings |
| `pingaccess_global_unprotected_resource` | `/globalUnprotectedResources` | Global wildcard resource bypass rules |
| `pingaccess_third_party_service` | `/thirdPartyServices` | Target service connection and TLS settings |
| `pingaccess_version` | `/version` | Read-only data source |
| `pingaccess_environment` | `/environment` | Read-only environment metadata (raw JSON) |
| `pingaccess_admin_session_info` | `/adminSessionInfo` | Read-only administrator session metadata (raw JSON) |
| `pingaccess_admin_session_check` | `/adminSessionInfo/checkOnly` | Read-only session validity check (raw JSON) |
| `pingaccess_users` | `/users` | Read-only administrator user catalog (raw JSON) |
| `pingaccess_http_monitoring` | `/httpConfig/monitoring` | Read-only HTTP monitoring settings (raw JSON) |
| `pingaccess_log_settings` | `/logSettings` | Read-only logging settings (raw JSON) |
| `pingaccess_application_defaults` | `/defaults/entities/application` | Read-only application defaults (raw JSON) |
| `pingaccess_token_provider_metadata` | `/auth/tokenProvider/metadata` | Read-only token-provider metadata (raw JSON) |
| `pingaccess_oidc_scopes` | `/auth/oidc/scopes` | Read-only OIDC scope catalog (raw JSON) |
| `pingaccess_oidc_provider_metadata` | `/oidc/provider/metadata` | Read-only OIDC provider metadata (raw JSON) |
| `pingaccess_pingfederate_metadata` | `/pingfederate/metadata` | Read-only PingFederate metadata (raw JSON) |
| `pingaccess_pingfederate_runtime_metadata` | `/pingfederate/runtime/metadata` | Read-only PingFederate runtime metadata (raw JSON) |
| `pingaccess_admin_configuration` | `/adminConfig` | Read-only administrator configuration (raw JSON) |
| `pingaccess_admin_replicas` | `/adminConfig/replicaAdmins` | Read-only replica-administrator inventory (raw JSON) |
| `pingaccess_replica_admin_config` | `/adminConfig/replicaAdmins/{id}/config` | Read-only sensitive replica configuration file (POST action) |
| `pingaccess_application_resources` | `/applications/resources` | Read-only application-resource catalog (raw JSON) |
| `pingaccess_auth_basic` | `/auth/basic` | Read-only administrator basic-auth settings (raw JSON) |
| `pingaccess_auth_oauth` | `/auth/oauth` | Read-only administrator OAuth settings (raw JSON) |
| `pingaccess_auth_oidc` | `/auth/oidc` | Read-only administrator OIDC settings (raw JSON) |
| `pingaccess_auth_token_provider` | `/auth/tokenProvider` | Read-only administrator token-provider settings (raw JSON) |
| `pingaccess_auth_web_session` | `/auth/webSession` | Read-only administrator web-session auth settings (raw JSON) |
| `pingaccess_auth_token_key_set` | `/authTokenManagement/keySet` | Read-only auth-token key set (raw JSON) |
| `pingaccess_config_import_workflows` | `/config/import/workflows` | Read-only configuration-import workflow list (raw JSON) |
| `pingaccess_pingone_advanced_identity_cloud_metadata` | `/pingone/advancedIdentityCloud/metadata` | Read-only PingOne Advanced Identity Cloud metadata (raw JSON) |
| `pingaccess_pingone_customers_metadata` | `/pingone/customers/metadata` | Read-only PingOne customer metadata (raw JSON) |
| `pingaccess_pingone_connection_metadata` | `/pingone/connections/{id}/metadata` | Read-only PingOne connection metadata (raw JSON) |
| `pingaccess_key_pair_key_algorithms` | `/keyPairs/keyAlgorithms` | Read-only key-pair algorithm catalog (raw JSON) |
| `pingaccess_key_pair_subject_alternative_types` | `/keyPairs/subjectAlternativeTypes` | Read-only subject alternative-name type catalog (raw JSON) |
| `pingaccess_application_resource_methods` | `/applications/resources/methods` | Read-only application resource method catalog (raw JSON) |
| `pingaccess_ruleset_element_types` | `/rulesets/elementTypes` | Read-only ruleset element-type catalog (raw JSON) |
| `pingaccess_ruleset_success_criteria` | `/rulesets/successCriteria` | Read-only ruleset success-criteria catalog (raw JSON) |
| `pingaccess_web_session_cookie_types` | `/webSessionManagement/cookieTypes` | Read-only web-session cookie-type catalog (raw JSON) |
| `pingaccess_web_session_encryption_algorithms` | `/webSessionManagement/encryptionAlgorithms` | Read-only web-session encryption catalog (raw JSON) |
| `pingaccess_web_session_oidc_login_types` | `/webSessionManagement/oidcLoginTypes` | Read-only web-session OIDC login catalog (raw JSON) |
| `pingaccess_web_session_oidc_scopes` | `/webSessionManagement/oidcScopes` | Read-only web-session OIDC scope catalog (raw JSON) |
| `pingaccess_web_session_request_preservation_types` | `/webSessionManagement/requestPreservationTypes` | Read-only request-preservation catalog (raw JSON) |
| `pingaccess_web_session_signing_algorithms` | `/webSessionManagement/signingAlgorithms` | Read-only web-session signing catalog (raw JSON) |
| `pingaccess_web_session_web_storage_types` | `/webSessionManagement/webStorageTypes` | Read-only web-session storage catalog (raw JSON) |
| `pingaccess_key_pair_certificate` | `/keyPairs/{id}/certificate` | Read-only key-pair certificate artifact |
| `pingaccess_key_pair_csr` | `/keyPairs/{id}/csr` | Read-only key-pair CSR artifact |
| `pingaccess_certificate_file` | `/certificates/{id}/file` | Read-only decoded certificate file artifact |
| `pingaccess_reserved_application_resources` | `/applications/reserved` | Read-only reserved application resources |
| `pingaccess_reserved_application` | `/applications/reserved` | Singleton reserved application settings (JSON) |
| `pingaccess_response_generator_descriptors` | `/applications/resources/responseGenerators/descriptors` | Read-only response-generator descriptors |
| `pingaccess_acme_default_server` | `/acme/servers/default` | Read-only default ACME server |
| `pingaccess_agent_certificates` | `/agents/certificates` | Read-only agent certificate catalog |
| `pingaccess_engine_certificates` | `/engines/certificates` | Read-only engine certificate catalog |
| `pingaccess_notification_publisher_actions` | `/notificationPublishers/{id}/actions` | Read-only notification publisher actions |
| `pingaccess_application_resource_matching_order` | `/applications/{id}/resourceMatchingEvaluationOrder` | Read-only application resource-matching order |
| `pingaccess_application_resource_auto_order` | `/applications/{id}/resources/autoOrder` | Read-only application automatic resource order |
| `pingaccess_notification_publisher_action` | `/notificationPublishers/{publisher_id}/actions/{action_id}/invokeAction` | Notification publisher action invocation |
| `pingaccess_agent_config` | `/agents/{agent_id}/config/{shared_secret_id}` | Read-only agent configuration artifact |
| `pingaccess_engine_config` | `/engines/{id}/config` | Read-only engine configuration artifact |
| `pingaccess_agent_certificate` | `/agents/certificates/{id}` | Read-only agent certificate artifact |
| `pingaccess_engine_certificate` | `/engines/certificates/{id}` | Read-only engine certificate artifact |

All managed resources support create, read, update, delete, import, removal
from state after a remote `404`, and idempotent refresh.

Applications expose PingAccess 9.1 additions including authentication
challenge policy, risk policy, sideband client, reserved-resource deployment,
empty-path behavior, optional DPoP settings, and per-application extended
properties. Extended-property keys must first be declared in PingAccess's
global Extended Properties configuration. For example:

```hcl
resource "pingaccess_application" "api" {
  # Required application settings omitted here.

  dpop_settings = {
    override_dpop_settings = true
    dpop_type              = "REQUIRED"
    nonce_required         = true
    dpop_proof_lifetime    = 120
  }

  extended_properties = {
    environment = {
      values = ["development"]
    }
  }
}
```

Plugin/workflow payloads that vary by installation remain validated JSON
attributes on their typed resources.

Web-session client secrets are preserved from configuration on refresh because
PingAccess returns concealed values that cannot be compared to plaintext. Identity
mapping configuration remains JSON text and descriptor-based class validation is
deferred until the descriptor contract is modeled.

See [API_COVERAGE.md](API_COVERAGE.md) for the current Swagger route-template
inventory, known method-level gaps, and endpoints that need live response
verification before promotion.

OAuth authorization-server settings are represented as a singleton resource;
its DPoP controls are available through the optional `dpop_settings` block.

The core fixture has passed create, in-place update, refresh-only no-change,
simple import, composite `application/resource` import, and destroy against the
emulator.

For a more realistic live-service test, see
[examples/api-web-service](examples/api-web-service/README.md). It includes a
small JSON API and HTML backend, plus Terraform for separate PingAccess API and
Web applications and their resources. Resource creation is opt-in; end-to-end
proxy requests additionally require an active PingAccess engine listener.

## Develop locally

Build the provider:

```powershell
cd provider
go build -o ../.terraform-dev/terraform-provider-pingaccess_v0.1.0.exe .
```

Copy `dev.tfrc.example` to `dev.tfrc`, replace the development directory if
needed, and set `TF_CLI_CONFIG_FILE` to that file. The fixture defaults to a
real PingAccess Admin API at `https://localhost:9000`; provide credentials via
`PINGACCESS_USERNAME` and `PINGACCESS_PASSWORD` (and set
`PINGACCESS_INSECURE_SKIP_VERIFY=true` only for a controlled self-signed test
instance). To run against the local emulator, override the URL explicitly:

The core fixture is a mutating acceptance fixture: review its names,
certificates, plugin classes, and policies before applying it to a real
installation. A read-only version check can be run with
`terraform '-chdir=.\examples\core' plan` before any apply.

For a real instance, set `PINGACCESS_BASEURL=https://localhost:9000`,
`PINGACCESS_USERNAME`, and `PINGACCESS_PASSWORD`, then run a refresh-only plan
with `-var='pingaccess_insecure_skip_verify=true'` when the admin certificate
is self-signed.

```powershell
$env:TF_CLI_CONFIG_FILE = "$PWD/dev.tfrc"
# Real PingAccess (default https://localhost:9000):
terraform '-chdir=.\examples\core' apply
# Local emulator instead:
terraform '-chdir=.\examples\core' apply -var='pingaccess_base_url=http://localhost:19000'
terraform '-chdir=.\examples\core' plan -detailed-exitcode
terraform '-chdir=.\examples\core' destroy
```

Run provider tests with:

```powershell
go test ./...
```

The development source address is `local/pingaccess`. A release must replace
that address with the registry namespace selected by the maintainer.

See [MIGRATION.md](MIGRATION.md) before moving existing state.
