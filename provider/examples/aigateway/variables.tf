variable "pingaccess_base_url" {
  description = "PingAccess Admin API URL."
  type        = string
  default     = "http://localhost:19100"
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
  description = "Create or destroy the configuration. Keep false for a read-only plan."
  type        = bool
  default     = false
}

variable "application_prefix" {
  description = "Prefix for the PingAccess objects this example creates."
  type        = string
  default     = "aigateway"

  validation {
    condition     = can(regex("^[a-zA-Z0-9][a-zA-Z0-9-]{1,24}$", var.application_prefix))
    error_message = "application_prefix must be 2-25 letters, digits, or hyphens and start with a letter or digit."
  }
}

variable "environment_id" {
  description = "The AuthStack environment this configuration fronts (its id, a UUID)."
  type        = string

  validation {
    condition     = can(regex("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$", var.environment_id))
    error_message = "environment_id must be a UUID."
  }
}

variable "gateway_target" {
  description = "host:port of the AI Gateway as the PingAccess engine reaches it. 'aigateway:18087' when both run on the authstack_default network."
  type        = string
  default     = "aigateway:18087"
}

variable "virtual_host" {
  description = "Host name clients use to reach the gateway through PingAccess."
  type        = string
  default     = "aigateway-pa.authstack.darkedges.com"
}

variable "virtual_host_port" {
  description = "Public port configured on the PingAccess virtual host."
  type        = number
  default     = 443
}

variable "require_https" {
  description = "Require HTTPS on the applications."
  type        = bool
  default     = true
}

variable "require_authstack_token_for_applications" {
  description = "Also require an AuthStack token (Authorization header) from applications calling a gateway, in addition to the gateway token."
  type        = bool
  default     = false
}
