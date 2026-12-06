# PingAccess in front of an AI Gateway environment (darkedges/aigateway). One copy of this configuration per AuthStack
# environment: the objects are named after it.
#
# What each part is for:
#   /v1/environments/*   the console's API, called with the person's AuthStack token: PingAccess validates that token.
#   /v1/*                applications calling a gateway. The gateway checks its own token (cf-aig-authorization), so
#                        PingAccess lets these through unless `require_authstack_token_for_applications` is set.
#   /client/v4/*         the Cloudflare-compatible management API (Terraform). It is called with a management token that is
#                        not a JWT, so PingAccess cannot validate it: the gateway does.
#   /admin/*             the console's static files; the console signs in by itself.
#
# Not enforced against anything in this repository's emulator: it stores this configuration and does not proxy.
terraform {
  required_providers {
    pingaccess = {
      source  = "local/pingaccess"
      version = "0.1.0"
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

locals {
  create = var.enable_mutations ? 1 : 0
  name   = "${var.application_prefix}-${substr(var.environment_id, 0, 8)}"
}

# The gateway as PingAccess's engine reaches it (not as the Terraform client does).
resource "pingaccess_site" "gateway" {
  count   = local.create
  name    = "${local.name}-site"
  targets = [var.gateway_target]
  secure  = false
}

resource "pingaccess_virtualhost" "gateway" {
  count = local.create
  host  = var.virtual_host
  port  = var.virtual_host_port
}

# Validates AuthStack-issued tokens for this environment. The class and the field names are those of the repository's
# `core` example; check them against `data.pingaccess_descriptors` on a real PingAccess before relying on this.
resource "pingaccess_access_token_validator" "authstack" {
  count      = local.create
  name       = "${local.name}-authstack"
  class_name = "com.pingidentity.pa.accesstokenvalidators.JwksEndpoint"
  configuration = {
    path                 = "/${var.environment_id}/as/jwks"
    subjectAttributeName = "sub"
  }
}

resource "pingaccess_application" "api" {
  count               = local.create
  application_type    = "API"
  name                = "${local.name}-api"
  description         = "AI Gateway: console API and applications"
  context_root        = "/v1"
  destination         = "Site"
  enabled             = true
  require_https       = var.require_https
  access_validator_id = pingaccess_access_token_validator.authstack[0].id
  site_id             = pingaccess_site.gateway[0].id
  virtual_host_ids    = [pingaccess_virtualhost.gateway[0].id]
}

resource "pingaccess_application_resource" "console_api" {
  count          = local.create
  application_id = pingaccess_application.api[0].id
  name           = "Console API"
  methods        = ["GET", "POST", "PUT", "PATCH", "DELETE"]

  path_patterns {
    pattern = "/environments/*"
    type    = "WILDCARD"
  }
}

resource "pingaccess_application_resource" "data_plane" {
  count          = local.create
  application_id = pingaccess_application.api[0].id
  name           = "Applications calling a gateway"
  methods        = ["GET", "POST", "PUT", "PATCH", "DELETE"]
  unprotected    = !var.require_authstack_token_for_applications

  path_patterns {
    pattern = "/${var.environment_id}/*"
    type    = "WILDCARD"
  }
}

resource "pingaccess_application" "management" {
  count            = local.create
  application_type = "API"
  name             = "${local.name}-management"
  description      = "AI Gateway: Cloudflare-compatible management API (its own tokens)"
  context_root     = "/client/v4"
  destination      = "Site"
  enabled          = true
  require_https    = var.require_https
  site_id          = pingaccess_site.gateway[0].id
  virtual_host_ids = [pingaccess_virtualhost.gateway[0].id]
}

resource "pingaccess_application_resource" "management" {
  count          = local.create
  application_id = pingaccess_application.management[0].id
  name           = "Management API"
  methods        = ["GET", "POST", "PUT", "DELETE"]
  unprotected    = true

  path_patterns {
    pattern = "/accounts/${var.environment_id}/*"
    type    = "WILDCARD"
  }
}

resource "pingaccess_application" "console" {
  count            = local.create
  application_type = "API"
  name             = "${local.name}-console"
  description      = "AI Gateway: console files"
  context_root     = "/admin"
  destination      = "Site"
  enabled          = true
  require_https    = var.require_https
  site_id          = pingaccess_site.gateway[0].id
  virtual_host_ids = [pingaccess_virtualhost.gateway[0].id]
}

resource "pingaccess_application_resource" "console" {
  count          = local.create
  application_id = pingaccess_application.console[0].id
  name           = "Console files"
  methods        = ["GET"]
  unprotected    = true

  path_patterns {
    pattern = "/*"
    type    = "WILDCARD"
  }
}
