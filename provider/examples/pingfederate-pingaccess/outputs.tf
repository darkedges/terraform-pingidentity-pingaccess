output "pingfederate_oauth_role_status" {
  description = "OAuth AS and OpenID Connect role status currently reported by PingFederate. Enable these in PingFederate before applying if either is false."
  value = {
    oauth_enabled = data.pingfederate_server_settings.current.roles_and_protocols.oauth_role.enable_oauth
    oidc_enabled  = data.pingfederate_server_settings.current.roles_and_protocols.oauth_role.enable_open_id_connect
  }
}

data "pingfederate_server_settings" "current" {}

output "protected_app_url" {
  description = "URL for the protected demo app. The request Host must match web_virtual_host."
  value       = "https://${var.web_virtual_host}${var.pingaccess_engine_host_port == 443 ? "" : ":${var.pingaccess_engine_host_port}"}/${var.application_prefix}-secure/"
}

output "protected_debug_url" {
  description = "Local-demo diagnostics page; forwarded headers and JWT payloads are shown with raw credentials redacted."
  value       = "https://${var.web_virtual_host}${var.pingaccess_engine_host_port == 443 ? "" : ":${var.pingaccess_engine_host_port}"}/${var.application_prefix}-secure/debug"
}

output "curl_command" {
  description = "PowerShell curl.exe command that routes the configured host name to the local PingAccess engine."
  value       = "curl.exe -k --resolve ${var.web_virtual_host}:${var.pingaccess_engine_host_port}:127.0.0.1 \"https://${var.web_virtual_host}:${var.pingaccess_engine_host_port}/${var.application_prefix}-secure/\""
}

output "demo_login_credentials" {
  description = "Non-secret test account name. The password is supplied using test_user_password and is intentionally not output."
  value       = var.test_username
}

output "pingaccess_objects" {
  description = "Object IDs created by this example, when enable_mutations is true."
  value = var.enable_mutations ? {
    application               = pingaccess_application.protected_web[0].id
    site                      = pingaccess_site.backend[0].id
    virtualhost               = pingaccess_virtualhost.web[0].id
    web_session               = pingaccess_websession.federated[0].id
    trusted_certificate_group = local.pingfederate_trusted_certificate_group_id
  } : {}
}
