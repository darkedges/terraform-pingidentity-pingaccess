variable "pingaccess_base_url" {
  description = "PingAccess Admin URL. Use https://localhost:9000 for a real instance or override with the emulator URL."
  type        = string
  default     = "https://localhost:9000"
}

variable "pingaccess_context" {
  description = "PingAccess Admin API context path."
  type        = string
  default     = "/pa-admin-api/v3"
}

variable "pingaccess_username" {
  description = "PingAccess administrator username; null uses PINGACCESS_USERNAME."
  type        = string
  default     = null
}

variable "pingaccess_password" {
  description = "PingAccess administrator password; null uses PINGACCESS_PASSWORD."
  type        = string
  sensitive   = true
  default     = null
}

variable "pingaccess_insecure_skip_verify" {
  description = "Disable TLS verification for a controlled development instance with a self-signed certificate."
  type        = bool
  default     = false
}
