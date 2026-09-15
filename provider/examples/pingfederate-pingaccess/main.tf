terraform {
  required_version = ">= 1.4.0"

  required_providers {
    pingaccess = {
      source  = "local/pingaccess"
      version = "0.1.0"
    }
    pingfederate = {
      source  = "pingidentity/pingfederate"
      version = "~> 1.9"
    }
  }
}

provider "pingaccess" {
  base_url             = var.pingaccess_base_url
  context              = var.pingaccess_context
  username             = var.pingaccess_username
  password             = var.pingaccess_password
  insecure_skip_verify = var.pingaccess_insecure_skip_verify
}

provider "pingfederate" {
  https_host                          = var.pingfederate_admin_url
  admin_api_path                      = "/pf-admin-api/v1"
  username                            = var.pingfederate_admin_username
  password                            = var.pingfederate_admin_password
  product_version                     = var.pingfederate_product_version
  insecure_trust_all_tls              = var.pingfederate_insecure_trust_all_tls
  x_bypass_external_validation_header = true
}

locals {
  create_resources                          = var.enable_mutations ? 1 : 0
  web_context_root                          = "/${var.application_prefix}-secure"
  resource_server_id                        = "${var.application_prefix}-pa-rs"
  web_management_id                         = "${var.application_prefix}-pa-wam"
  id_prefix                                 = replace(var.application_prefix, "-", "")
  credential_validator_id                   = "${local.id_prefix}PCV"
  html_form_adapter_id                      = "${local.id_prefix}HtmlForm"
  token_manager_id                          = "${local.id_prefix}ATM"
  oidc_policy_id                            = "${var.application_prefix}-OIDC"
  pingfederate_trust_certificate_files      = local.create_resources == 1 && var.pingaccess_trusted_certificate_group_id == null ? distinct([filebase64(var.pingfederate_admin_certificate_file), filebase64(var.pingfederate_runtime_certificate_file)]) : []
  pingfederate_trusted_certificate_group_id = var.pingaccess_trusted_certificate_group_id != null ? var.pingaccess_trusted_certificate_group_id : tonumber(pingaccess_trusted_certificate_group.pingfederate[0].id)
}

# Keep PingFederate's published OIDC issuer reachable from both the browser
# and the PingAccess container. The container network aliases this hostname
# to PingFederate, while the local hosts file maps it to 127.0.0.1.
resource "pingfederate_server_settings" "oidc_base_url" {
  count = local.create_resources

  federation_info = {
    base_url        = "https://${var.pingfederate_runtime_host}:${var.pingfederate_runtime_port}"
    saml_2_entity_id = "evaluation"
  }
}

# Terraform's Simple Username Password Credential Validator is intentionally
# used as a one-user test identity store. Do not use it as a production store.
resource "pingfederate_password_credential_validator" "demo_user" {
  count        = local.create_resources
  validator_id = local.credential_validator_id
  name         = "${var.application_prefix} demo user PCV"

  plugin_descriptor_ref = {
    id = "org.sourceid.saml20.domain.SimpleUsernamePasswordCredentialValidator"
  }

  attribute_contract = {}

  configuration = {
    tables = [
      {
        name = "Users"
        rows = [
          {
            fields = [
              {
                name  = "Username"
                value = var.test_username
              },
              {
                name  = "Relax Password Requirements"
                value = "false"
              }
            ]
            sensitive_fields = [
              {
                name  = "Password"
                value = var.test_user_password
              },
              {
                name  = "Confirm Password"
                value = var.test_user_password
              }
            ]
            default_row = false
          }
        ]
      }
    ]
  }
}

resource "pingfederate_idp_adapter" "html_form" {
  count      = local.create_resources
  adapter_id = local.html_form_adapter_id
  name       = "${var.application_prefix} HTML Form"

  plugin_descriptor_ref = {
    id = "com.pingidentity.adapters.htmlform.idp.HtmlFormIdpAuthnAdapter"
  }

  configuration = {
    fields = [
      {
        name  = "Challenge Retries"
        value = "3"
      },
      {
        name  = "Session State"
        value = "None"
      },
      {
        name  = "Session Timeout"
        value = "60"
      },
      {
        name  = "Session Max Timeout"
        value = "720"
      }
    ]

    tables = [
      {
        name = "Credential Validators"
        rows = [
          {
            fields = [
              {
                name  = "Password Credential Validator Instance"
                value = pingfederate_password_credential_validator.demo_user[0].validator_id
              }
            ]
            default_row = false
          }
        ]
      }
    ]
  }

  attribute_contract = {
    core_attributes = [
      {
        name      = "username"
        pseudonym = true
      }
    ]
  }

  attribute_mapping = {
    attribute_contract_fulfillment = {
      username = {
        source = {
          type = "ADAPTER"
        }
        value = "username"
      }
    }
    attribute_sources = []
    issuance_criteria = {
      conditional_criteria = []
    }
  }
}

resource "pingfederate_oauth_idp_adapter_mapping" "html_form" {
  count      = local.create_resources
  mapping_id = pingfederate_idp_adapter.html_form[0].id

  attribute_contract_fulfillment = {
    USER_NAME = {
      source = {
        type = "ADAPTER"
      }
      value = "username"
    }
    USER_KEY = {
      source = {
        type = "ADAPTER"
      }
      value = "username"
    }
  }

  depends_on = [pingfederate_idp_adapter.html_form]
}

resource "pingfederate_oauth_access_token_manager" "reference_tokens" {
  count      = local.create_resources
  manager_id = local.token_manager_id
  name       = "${var.application_prefix} reference token manager"

  plugin_descriptor_ref = {
    id = "org.sourceid.oauth20.token.plugin.impl.ReferenceBearerAccessTokenManagementPlugin"
  }

  configuration = {
    fields = [
      { name = "Token Length", value = "56" },
      { name = "Token Lifetime", value = "240" },
      { name = "Lifetime Extension Policy", value = "NONE" },
      { name = "Maximum Token Lifetime", value = "" },
      { name = "Lifetime Extension Threshold Percentage", value = "30" },
      { name = "Mode for Synchronous RPC", value = "3" },
      { name = "RPC Timeout", value = "500" },
      { name = "Expand Scope Groups", value = "false" }
    ]
  }

  attribute_contract = {
    extended_attributes = [
      {
        name = "Username"
      }
    ]
  }

  access_control_settings = {
    restrict_clients = false
  }

  session_validation_settings = {
    check_valid_authn_session       = false
    check_session_revocation_status = false
    update_authn_session_activity   = false
    include_session_id              = false
  }
}

resource "pingfederate_oauth_access_token_mapping" "username" {
  count = local.create_resources

  context = {
    type = "DEFAULT"
  }

  access_token_manager_ref = {
    id = pingfederate_oauth_access_token_manager.reference_tokens[0].id
  }

  attribute_contract_fulfillment = {
    Username = {
      source = {
        type = "OAUTH_PERSISTENT_GRANT"
      }
      value = "USER_KEY"
    }
  }
}

resource "pingfederate_openid_connect_policy" "demo" {
  count     = local.create_resources
  policy_id = local.oidc_policy_id
  name      = "${var.application_prefix} OIDC policy"

  access_token_manager_ref = {
    id = pingfederate_oauth_access_token_manager.reference_tokens[0].id
  }

  attribute_contract = {
    extended_attributes = []
  }

  attribute_mapping = {
    attribute_contract_fulfillment = {
      sub = {
        source = {
          type = "TOKEN"
        }
        value = "Username"
      }
    }
    attribute_sources = []
    issuance_criteria = {
      conditional_criteria = []
    }
  }
}

resource "pingfederate_openid_connect_settings" "default" {
  count = local.create_resources

  default_policy_ref = {
    id = pingfederate_openid_connect_policy.demo[0].policy_id
  }
}

resource "pingfederate_oauth_client" "resource_server" {
  count     = local.create_resources
  client_id = local.resource_server_id
  name      = "${var.application_prefix} PingAccess resource server"
  enabled   = true

  client_auth = {
    type   = "SECRET"
    secret = var.resource_server_client_secret
  }

  grant_types                      = ["ACCESS_TOKEN_VALIDATION"]
  validate_using_all_eligible_atms = true
}

resource "pingfederate_oauth_client" "web_management" {
  count     = local.create_resources
  client_id = local.web_management_id
  name      = "${var.application_prefix} PingAccess web management"
  enabled   = true

  client_auth = {
    type   = "SECRET"
    secret = var.web_management_client_secret
  }

  bypass_approval_page = true
  default_access_token_manager_ref = {
    id = pingfederate_oauth_access_token_manager.reference_tokens[0].id
  }
  grant_types = ["AUTHORIZATION_CODE", "REFRESH_TOKEN"]
  redirect_uris = [
    "https://${var.web_virtual_host}${var.pingaccess_engine_host_port == 443 ? "" : ":${var.pingaccess_engine_host_port}"}/pa/oidc/cb"
  ]

  oidc_policy = {
    policy_group = {
      id = pingfederate_openid_connect_policy.demo[0].id
    }
  }
}

# Optional browser-facing certificate wiring. The generated PFX contains the
# private key and SAN certificate; the CA is trusted separately by Windows.
resource "pingfederate_keypairs_ssl_server_key" "browser" {
  count     = local.create_resources * (var.use_browser_certificate ? 1 : 0)
  key_id    = "${local.id_prefix}-browser"
  file_data = filebase64(var.browser_certificate_pfx_file)
  format    = "PKCS12"
  password  = var.browser_certificate_pfx_password
}

resource "pingfederate_keypairs_ssl_server_settings" "browser" {
  count = local.create_resources * (var.use_browser_certificate ? 1 : 0)

  admin_console_cert_ref      = { id = pingfederate_keypairs_ssl_server_key.browser[0].id }
  runtime_server_cert_ref     = { id = pingfederate_keypairs_ssl_server_key.browser[0].id }
  active_admin_console_certs  = [{ id = pingfederate_keypairs_ssl_server_key.browser[0].id }]
  active_runtime_server_certs = [{ id = pingfederate_keypairs_ssl_server_key.browser[0].id }]

  depends_on = [pingfederate_keypairs_ssl_server_key.browser]
}

resource "pingaccess_key_pair" "browser" {
  count     = local.create_resources * (var.use_browser_certificate ? 1 : 0)
  alias     = "${var.application_prefix}-browser"
  file_data = filebase64(var.browser_certificate_pfx_file)
  password  = var.browser_certificate_pfx_password
}

resource "pingaccess_https_listener" "engine_browser" {
  count                         = local.create_resources * (var.use_browser_certificate ? 1 : 0)
  name                          = "ENGINE"
  key_pair_id                   = tonumber(pingaccess_key_pair.browser[0].id)
  use_server_cipher_suite_order = false

  depends_on = [pingaccess_key_pair.browser]
}

# Import the public TLS certificates presented by the two PingFederate
# listeners, then trust only those certificates in PingAccess. The Make targets
# refresh these files from the live containers before Terraform runs.
resource "pingaccess_certificate" "pingfederate" {
  for_each = {
    for certificate_data in local.pingfederate_trust_certificate_files : substr(sha256(certificate_data), 0, 12) => certificate_data
  }

  alias     = "${var.application_prefix}-pf-${each.key}"
  file_data = each.value

  lifecycle {
    create_before_destroy = true
  }
}

resource "pingaccess_trusted_certificate_group" "pingfederate" {
  count    = local.create_resources * (var.pingaccess_trusted_certificate_group_id == null ? 1 : 0)
  name     = "${var.application_prefix} PingFederate TLS"
  cert_ids = [for certificate in values(pingaccess_certificate.pingfederate) : certificate.id]
}

# PingAccess's three singleton provider settings point at PingFederate.
resource "pingaccess_pingfederate_admin" "connection" {
  count                        = local.create_resources
  authentication_type          = "Basic"
  admin_username               = var.pingfederate_admin_username
  admin_password               = var.pingfederate_admin_password
  host                         = var.pingfederate_admin_host
  port                         = var.pingfederate_admin_port
  secure                       = true
  skip_hostname_verification   = true
  trusted_certificate_group_id = local.pingfederate_trusted_certificate_group_id

  depends_on = [
    pingfederate_oauth_client.resource_server,
    pingaccess_trusted_certificate_group.pingfederate,
  ]
}

resource "pingaccess_pingfederate_runtime" "connection" {
  count                         = local.create_resources
  issuer                        = "https://${var.pingfederate_runtime_host}:${var.pingfederate_runtime_port}"
  host                          = var.pingfederate_runtime_host
  port                          = var.pingfederate_runtime_port
  secure                        = true
  back_channel_secure           = true
  skip_hostname_verification    = true
  trusted_certificate_group_id  = local.pingfederate_trusted_certificate_group_id
  private_key_jwt_audience_type = "AUDIENCE"

  depends_on = [
    pingfederate_oauth_client.web_management,
    pingfederate_server_settings.oidc_base_url,
  ]
}

resource "pingaccess_pingfederate_access_tokens" "resource_server" {
  count                   = local.create_resources
  subject_attribute_name  = "UserName"
  use_token_introspection = true
  cache_tokens            = true

  client_credentials {
    client_id = local.resource_server_id

    client_secret {
      value = var.resource_server_client_secret
    }
  }

  depends_on = [pingaccess_pingfederate_admin.connection]
}

resource "pingaccess_site" "backend" {
  count   = local.create_resources
  name    = "${var.application_prefix}-secure-web-site"
  targets = ["${var.backend_target_host}:${var.backend_port}"]
}

resource "pingaccess_virtualhost" "web" {
  count = local.create_resources
  host  = var.web_virtual_host
  port  = var.pingaccess_engine_host_port
}

resource "pingaccess_websession" "federated" {
  count           = local.create_resources

  # OIDC provider metadata is captured when a session is created. Create a
  # replacement before deleting the old session so the protected application
  # can be rewired without a transient invalid reference.
  lifecycle {
    create_before_destroy = true
  }

  name            = "${var.application_prefix} PingFederate OIDC session"
  audience        = "${var.application_prefix}-web"
  oidc_login_type = "Code"
  request_profile = false
  # PingAccess adds the mandatory `openid` scope. Keep optional scopes empty
  # because the stock PingFederate profile does not enable the `profile`
  # common scope by default.
  scopes = []

  client_credentials {
    client_id = local.web_management_id

    client_secret {
      value = var.web_management_client_secret
    }
  }

  depends_on = [
    pingaccess_pingfederate_runtime.connection,
    pingfederate_oauth_client.web_management
  ]
}

# Emit a signed, diagnostic-only JWT containing the OIDC session attributes to
# the demo backend. This makes the received identity data observable without
# exposing the browser's PingAccess session cookie.
resource "pingaccess_identity_mapping" "auth_debug" {
  count      = local.create_resources
  class_name = "com.pingidentity.pa.identitymappings.JwtIdentityMapping"
  name       = "${var.application_prefix}-auth-debug"

  configuration = jsonencode({
    headerName = "X-PingAccess-Auth"
    audience   = "${var.application_prefix}-debug"
    attributeMappings = [
      { subject = true, userAttributeName = "sub", jwtClaimName = "sub" },
      { userAttributeName = "id_token", jwtClaimName = "id_token" },
      { userAttributeName = "access_token", jwtClaimName = "access_token" },
    ]
    cacheJwt = true
  })
}

resource "pingaccess_application" "protected_web" {
  count            = local.create_resources
  application_type = "Web"
  name             = "${var.application_prefix}-federated-web"
  description      = "Demo web app protected by PingAccess and authenticated by PingFederate HTML Form."
  context_root     = local.web_context_root
  destination      = "Site"
  enabled          = true
  require_https    = true
  site_id          = pingaccess_site.backend[0].id
  virtual_host_ids = [pingaccess_virtualhost.web[0].id]
  web_session_id   = pingaccess_websession.federated[0].id

  identity_mapping_ids {
    web = pingaccess_identity_mapping.auth_debug[0].id
    api = "0"
  }
}

# Protect the auto-created root resource; PingAccess retains its own root
# methods and path patterns while the local provider updates this flag.
resource "pingaccess_application_resource" "protected_root" {
  count          = local.create_resources
  application_id = pingaccess_application.protected_web[0].id
  name           = "Root Resource"
  root_resource  = true
  unprotected    = false
}
