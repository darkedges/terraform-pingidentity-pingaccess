output "application_ids" {
  description = "PingAccess application ids, once created."
  value = var.enable_mutations ? {
    api        = pingaccess_application.api[0].id
    management = pingaccess_application.management[0].id
    console    = pingaccess_application.console[0].id
  } : {}
}
