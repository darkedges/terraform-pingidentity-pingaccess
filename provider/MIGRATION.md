# Migrating from iwarapter/pingaccess

Do not replace the provider address in production state until every resource
type present in that state is implemented by this provider.

1. Back up the Terraform state using the backend's normal versioning or backup
   mechanism.
2. Inventory managed PingAccess types:

   ```shell
   terraform state list
   ```

3. Confirm every listed `pingaccess_*` resource is present in the implemented
   table in `README.md`.
4. Change `required_providers.pingaccess.source` to the eventual published
   source address.
5. Replace the provider address in state:

   ```shell
   terraform state replace-provider \
     registry.terraform.io/iwarapter/pingaccess \
     registry.terraform.io/ORGANIZATION/pingaccess
   ```

6. Run `terraform plan -refresh-only`, inspect every proposed state change,
   and then run a normal plan. Do not apply if Terraform proposes unexpected
   replacement or deletion.

The provider keeps the historical provider arguments `base_url`, `context`,
`username`, and `password`. TLS certificate validation is now enabled by
default. Development systems with self-signed certificates can explicitly set
`insecure_skip_verify = true`.

Access-token validator `configuration` accepts both the legacy JSON heredoc and
the HCL object form. During refresh the provider preserves the configured value
because PingAccess can mask concealed fields and cannot return a stable
plaintext representation.

Web-session `client_credentials.client_secret.value` is handled the same way;
the encrypted response is not treated as a plaintext drift signal. Identity
mapping `configuration` remains a JSON string, and descriptor validation is not
yet enforced by the Framework provider.

Certificate imports use the historical base64 `file_data` attribute. Certificate
metadata is refreshed from PingAccess while the file payload is retained from
state because the normal certificate GET response does not include it.

`pingaccess_auth_token_management` is a singleton. Its delete operation resets
PingAccess auth-token settings to defaults, so declare only one instance.

`pingaccess_oauth_server` is also a singleton and maps to `/oauth/authServer`.
Its delete operation resets the authorization-server settings; declare only
one instance and review the required endpoints, targets, and certificate-group
ID before applying.

`pingaccess_third_party_service` maps to `/thirdPartyServices` and keeps target,
TLS, connection, availability, and proxy settings as first-class attributes.

`pingaccess_site_authenticator` maps to `/siteAuthenticators`; its plugin
`configuration` remains JSON text so existing provider configurations can be
migrated without reshaping plugin-specific fields.

`pingaccess_risk_policy` maps to `/riskPolicies` and uses the same JSON plugin
configuration convention.

`pingaccess_rejection_handler` maps to `/rejectionHandlers` and uses the same
JSON plugin configuration convention.

`pingaccess_shared_secret` accepts a sensitive `secret` value and preserves it
when PingAccess returns only a concealed or empty value during refresh.

`pingaccess_web_session_management` is a singleton mapped to
`/webSessionManagement`; delete resets the PingAccess session-management
defaults.

`pingaccess_notification_publisher` maps to `/notificationPublishers` and uses
the class/name/JSON configuration plugin contract.

`pingaccess_agent` exposes the stable agent fields directly; its IP source,
public keys, and certificate hash remain JSON attributes for installation
compatibility. `pingaccess_authentication_challenge_policy` similarly exposes
name/description while retaining the ordered challenge chain and default
response as JSON.

`pingaccess_ruleset` exposes name, success criteria, element type, and ordered
policy IDs as native Terraform attributes.

`pingaccess_sideband_client` exposes name and description directly and accepts
the required credential array as a sensitive JSON attribute.

`pingaccess_authn_req_list` exposes the name and ordered authentication
requirement identifiers as native Terraform attributes.

`pingaccess_engine` exposes engine settings and proxy/certificate IDs directly;
public keys and certificate hashes remain JSON attributes.

`pingaccess_acme_server` exposes name and URL while retaining ACME accounts as
sensitive JSON. `pingaccess_admin_replica` exposes replica settings with JSON
key/hash fields. `pingaccess_hsm_provider` keeps plugin configuration as JSON.
`pingaccess_pingone_connection` exposes TLS and proxy settings with a sensitive
credential attribute, and `pingaccess_license` models the singleton metadata.

The `pingaccess_descriptors` data source reads any descriptor catalog endpoint
(for example `/rules/descriptors`) and returns its items as JSON for dynamic
Terraform configuration generation.

The `pingaccess_key_pairs` data source inventories key pairs through
`/keyPairs` and supports the API filter parameter without changing server state.

`pingaccess_key_pair` selects `/keyPairs/generate` or `/keyPairs/import` based
on whether `file_data` is provided, then manages the resulting key pair by ID.

Static OAuth/OIDC key settings are available as a singleton JSON resource, and
the published public keys are available through the read-only JWKS data source.

Engine clustering and replica replication health are available as read-only
data sources and do not change PingAccess state.

`pingaccess_config_export` reads a complete JSON backup. `pingaccess_config_import`
performs an explicit import during create/update only; refresh is state-only.

Backup, engine registration-token, and replica-promotion operations are exposed
as explicit action resources. They execute only on create/update and remain
state-only during refresh and delete.

`pingaccess_config_export_workflow` starts the long-running export endpoint;
`pingaccess_config_workflows` reads pending export or import workflow status.

`pingaccess_unknown_resources_settings` manages the singleton unknown-resource
defaults and resets them on delete.

The HTTP request source resources and `pingaccess_extended_properties` expose
the remaining deterministic singleton settings through lossless JSON bodies;
their delete operations reset PingAccess defaults.

These resources previously used the raw-JSON compatibility schema in an
earlier development build. If such state exists, back it up and re-import the
resource with the new attributes; no automatic state upgrader is provided.

All previously registered raw-JSON compatibility resources have now been
promoted to explicit schemas. Plugin-specific configuration fields continue to
use JSON attributes where the PingAccess contract is intentionally extensible.

`pingaccess_proxy` maps to `/proxies`; its password is sensitive and remains
stable when PingAccess conceals it during refresh.

`pingaccess_redirect` maps to `/redirects` and models source/target host-port
objects as nested blocks.
