output "pingaccess_version" {
  description = "PingAccess version reached by the provider."
  value       = data.pingaccess_version.current.version
}

output "backend_urls" {
  description = "Direct URLs for verifying that the two local backend services are running."
  value = {
    api_health = "http://localhost:${var.api_backend_port}/healthz"
    api_hello  = "http://localhost:${var.api_backend_port}/api/v1/hello"
    api_echo   = "http://localhost:${var.api_backend_port}/api/v1/echo"
    web        = "http://localhost:${var.web_backend_port}/"
  }
}

output "pingaccess_test_commands" {
  description = "Example requests through the engine listener, if pingaccess_engine_origin is set."
  value = var.pingaccess_engine_origin == null ? {} : {
    api = "curl.exe -k -H \"Host: ${var.api_virtual_host}\" ${trimsuffix(var.pingaccess_engine_origin, "/")}${local.api_context_root}/v1/hello"
    web = "curl.exe -k -H \"Host: ${var.web_virtual_host}\" ${trimsuffix(var.pingaccess_engine_origin, "/")}${local.web_context_root}/"
  }
}

output "pingaccess_object_ids" {
  description = "IDs of the created PingAccess objects; empty unless enable_mutations=true."
  value = var.enable_mutations ? {
    api_site        = pingaccess_site.api[0].id
    web_site        = pingaccess_site.web[0].id
    api_virtualhost = pingaccess_virtualhost.api[0].id
    web_virtualhost = pingaccess_virtualhost.web[0].id
    api_application = pingaccess_application.api[0].id
    api_resource    = pingaccess_application_resource.api_v1[0].id
    web_application = pingaccess_application.web[0].id
    web_resource    = pingaccess_application_resource.web_root[0].id
  } : {}
}
