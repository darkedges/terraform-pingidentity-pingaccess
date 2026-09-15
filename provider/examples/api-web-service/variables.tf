variable "pingaccess_base_url" {
  description = "PingAccess Admin API URL."
  type        = string
  default     = "https://localhost:9000"
}

variable "pingaccess_context" {
  description = "PingAccess Admin API context path."
  type        = string
  default     = "/pa-admin-api/v3"
}

variable "pingaccess_username" {
  description = "PingAccess administrator username. Prefer PINGACCESS_USERNAME."
  type        = string
  default     = null
}

variable "pingaccess_password" {
  description = "PingAccess administrator password. Prefer PINGACCESS_PASSWORD."
  type        = string
  sensitive   = true
  default     = null
}

variable "pingaccess_insecure_skip_verify" {
  description = "Allow self-signed TLS for a controlled development instance."
  type        = bool
  default     = true
}

variable "enable_mutations" {
  description = "Create or destroy the demo PingAccess configuration. Keep false for a read-only plan."
  type        = bool
  default     = false
}

variable "application_prefix" {
  description = "Unique prefix for the PingAccess objects created by this example."
  type        = string
  default     = "pa-demo"

  validation {
    condition     = can(regex("^[a-zA-Z0-9][a-zA-Z0-9-]{1,24}$", var.application_prefix))
    error_message = "application_prefix must be 2-25 letters, digits, or hyphens and start with a letter or digit."
  }
}

variable "backend_target_host" {
  description = "Host name reachable from the PingAccess engine. Use host.docker.internal when PingAccess runs in Docker Desktop; use localhost when it runs natively."
  type        = string
  default     = "host.docker.internal"
}

variable "api_backend_port" {
  description = "Published port for the local JSON API backend."
  type        = number
  default     = 8081
}

variable "web_backend_port" {
  description = "Published port for the local web backend."
  type        = number
  default     = 8082
}

variable "api_virtual_host" {
  description = "Host name clients use to reach the API application through an engine listener."
  type        = string
  default     = "api.example.test"
}

variable "web_virtual_host" {
  description = "Host name clients use to reach the web application through an engine listener."
  type        = string
  default     = "web.example.test"
}

variable "virtual_host_port" {
  description = "Public port configured on the PingAccess virtual hosts."
  type        = number
  default     = 443
}

variable "pingaccess_engine_origin" {
  description = "Optional origin URL for an active PingAccess engine listener, for example https://localhost:3030. Leave null if no engine is available."
  type        = string
  default     = null
}
