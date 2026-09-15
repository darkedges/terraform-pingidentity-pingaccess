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

data "pingaccess_version" "current" {}

locals {
  api_context_root = "/${var.application_prefix}-api"
  web_context_root = "/${var.application_prefix}-web"
  create_resources = var.enable_mutations ? 1 : 0
}

# These two target services are started separately with docker compose. The
# backend host is how the PingAccess engine (not the Terraform client) reaches
# those services.
resource "pingaccess_site" "api" {
  count   = local.create_resources
  name    = "${var.application_prefix}-api-site"
  targets = ["${var.backend_target_host}:${var.api_backend_port}"]
}

resource "pingaccess_site" "web" {
  count   = local.create_resources
  name    = "${var.application_prefix}-web-site"
  targets = ["${var.backend_target_host}:${var.web_backend_port}"]
}

resource "pingaccess_virtualhost" "api" {
  count = local.create_resources
  host  = var.api_virtual_host
  port  = var.virtual_host_port
}

resource "pingaccess_virtualhost" "web" {
  count = local.create_resources
  host  = var.web_virtual_host
  port  = var.virtual_host_port
}

# Deliberately open test applications: no token validator or policy is
# attached, and their resources are marked unprotected. Do not copy this
# access model into production.
resource "pingaccess_application" "api" {
  count               = local.create_resources
  application_type    = "API"
  name                = "${var.application_prefix}-api"
  description         = "Terraform API demo; intentionally unprotected"
  context_root        = local.api_context_root
  destination         = "Site"
  enabled             = true
  require_https       = false
  access_validator_id = 0
  site_id             = pingaccess_site.api[0].id
  virtual_host_ids    = [pingaccess_virtualhost.api[0].id]
}

resource "pingaccess_application_resource" "api_v1" {
  count          = local.create_resources
  application_id = pingaccess_application.api[0].id
  name           = "API v1 demo endpoints"
  methods        = ["GET", "POST"]
  unprotected    = true

  path_patterns {
    pattern = "/v1/*"
    type    = "WILDCARD"
  }
}

resource "pingaccess_application" "web" {
  count            = local.create_resources
  application_type = "Web"
  name             = "${var.application_prefix}-web"
  description      = "Terraform web demo; intentionally unprotected"
  context_root     = local.web_context_root
  destination      = "Site"
  enabled          = true
  require_https    = false
  site_id          = pingaccess_site.web[0].id
  virtual_host_ids = [pingaccess_virtualhost.web[0].id]
}

# Manage PingAccess's automatically-created root resource for the demo page.
# PingAccess owns its methods and path patterns; the provider reads and preserves them.
resource "pingaccess_application_resource" "web_root" {
  count          = local.create_resources
  application_id = pingaccess_application.web[0].id
  name           = "Root Resource"
  root_resource  = true
  unprotected    = true
}
