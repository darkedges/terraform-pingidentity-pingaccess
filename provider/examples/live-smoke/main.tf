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

# Read-only checks are always enabled.
data "pingaccess_version" "live" {}
data "pingaccess_descriptors" "rules" {
  endpoint = "/rules/descriptors"
}
data "pingaccess_descriptor" "selected_rule" {
  for_each        = var.rule_descriptor_type == null ? {} : { selected = var.rule_descriptor_type }
  endpoint        = "/rules/descriptors"
  descriptor_type = each.value
}
data "pingaccess_key_pairs" "inventory" {}
data "pingaccess_engine_status" "live" {}
data "pingaccess_replica_admin_status" "live" {
  count = var.check_replica_admin_status ? 1 : 0
}
data "pingaccess_config_export" "snapshot" {}
data "pingaccess_static_oauth_oidc_jwks" "keys" {}
data "pingaccess_config_workflows" "exports" {
  kind = "export"
}

# Read-only schema-promotion checks. These exercise the singleton and
# integration metadata surfaces without creating or updating configuration.
data "pingaccess_environment" "live" {}
data "pingaccess_admin_session_info" "live" {
  count = var.check_admin_session_endpoints ? 1 : 0
}
data "pingaccess_admin_session_check" "live" {
  count = var.check_admin_session_endpoints ? 1 : 0
}
data "pingaccess_http_monitoring" "live" {}
data "pingaccess_log_settings" "live" {}
data "pingaccess_application_defaults" "live" {}
data "pingaccess_token_provider_metadata" "live" {}
data "pingaccess_oidc_scopes" "live" {}
data "pingaccess_oidc_provider_metadata" "live" {}
data "pingaccess_pingfederate_metadata" "live" {}
data "pingaccess_pingfederate_runtime_metadata" "live" {}
data "pingaccess_admin_configuration" "live" {}
data "pingaccess_admin_replicas" "live" {}
data "pingaccess_replica_admin_config" "selected" {
  for_each    = var.replica_admin_id == null ? {} : { selected = var.replica_admin_id }
  resource_id = each.value
}
data "pingaccess_application_resources" "live" {}
data "pingaccess_auth_basic" "live" {}
data "pingaccess_auth_oauth" "live" {}
data "pingaccess_auth_oidc" "live" {}
data "pingaccess_auth_token_provider" "live" {}
data "pingaccess_auth_web_session" "live" {}
data "pingaccess_auth_token_key_set" "live" {}
data "pingaccess_config_import_workflows" "live" {}
data "pingaccess_config_export_workflow_data" "selected" {
  for_each    = var.config_export_workflow_id == null ? {} : { selected = var.config_export_workflow_id }
  resource_id = each.value
}
data "pingaccess_pingone_advanced_identity_cloud_metadata" "live" {}
data "pingaccess_pingone_customers_metadata" "live" {}
data "pingaccess_pingone_connection_metadata" "selected" {
  for_each    = var.pingone_connection_id == null ? {} : { selected = var.pingone_connection_id }
  resource_id = each.value
}
