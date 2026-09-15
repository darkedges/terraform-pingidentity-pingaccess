variable "pingaccess_base_url" {
  description = "PingAccess Admin URL."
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
  description = "Opt in to create/update/delete smoke-test resources on the live instance."
  type        = bool
  default     = false
}

variable "check_replica_admin_status" {
  description = "Query replica-admin status. Primary PingAccess consoles return HTTP 503 for this replica-only endpoint."
  type        = bool
  default     = false
}

variable "check_admin_session_endpoints" {
  description = "Query admin session endpoints. These may return HTTP 403 when using API Basic authentication instead of a browser session."
  type        = bool
  default     = false
}

variable "pingone_connection_id" {
  description = "Optional existing PingOne connection ID whose metadata should be queried."
  type        = string
  default     = null
}

variable "config_export_workflow_id" {
  description = "Optional completed configuration-export workflow ID whose data should be read."
  type        = string
  default     = null
}

variable "rule_descriptor_type" {
  description = "Optional rule plugin type from the rule descriptor catalog to read individually."
  type        = string
  default     = null
}

variable "replica_admin_id" {
  description = "Optional existing replica-admin ID whose sensitive configuration file should be read."
  type        = string
  default     = null
}

variable "test_prefix" {
  description = "Prefix applied to resources created by this fixture."
  type        = string
  default     = "pa-live-smoke"
}

variable "agent_hostname" {
  description = "Hostname used only when the agent smoke test is enabled."
  type        = string
  default     = "localhost"
}

variable "agent_port" {
  description = "Port used only when the agent smoke test is enabled."
  type        = number
  default     = 3030
}
