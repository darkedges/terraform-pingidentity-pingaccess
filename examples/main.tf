terraform {
  required_providers {
    pingaccess = {
      source  = "iwarapter/pingaccess"
      version = "0.11.1"
    }
  }
}

variable "pingaccess_base_url" {
  type    = string
  default = "http://localhost:9000"
}

provider "pingaccess" {
  base_url = var.pingaccess_base_url
  context  = "/pa-admin-api/v3"
  username = "Administrator"
  password = "2Access"
}

resource "pingaccess_site" "example" {
  name    = "example"
  targets = ["localhost:8080"]
}

resource "pingaccess_virtualhost" "example" {
  host = "example.test"
  port = 443
}

output "site_id" {
  value = pingaccess_site.example.id
}
