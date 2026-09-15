terraform {
  required_providers {
    pingaccess = {
      source = "local/pingaccess"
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

resource "pingaccess_certificate" "example" {
  alias     = "provider-9-1-certificate"
  file_data = "dGVzdA=="
}

resource "pingaccess_trusted_certificate_group" "example" {
  name                        = "provider-9-1-trusted-group"
  cert_ids                    = ["0"]
  skip_certificate_date_check = true
  use_java_trust_store        = true

  revocation_checking {
    ocsp = true
  }
}

resource "pingaccess_availability_profile" "example" {
  class_name = "com.pingidentity.pa.ha.availability.ondemand.OnDemandAvailabilityPlugin"
  name       = "provider-9-1-availability"
  configuration = jsonencode({
    interval = 30
  })
}

resource "pingaccess_load_balancing_strategy" "example" {
  class_name = "com.pingidentity.pa.ha.lb.header.HeaderBasedLoadBalancingPlugin"
  name       = "provider-9-1-load-balancing"
  configuration = jsonencode({
    headerName = "X-Target"
  })
}

resource "pingaccess_identity_mapping" "example" {
  class_name = "com.pingidentity.pa.identitymapping.SubjectAttributeMapping"
  name       = "provider-9-1-identity-mapping"
  configuration = jsonencode({
    subjectAttributeName = "sub"
  })
}

resource "pingaccess_websession" "example" {
  audience = "provider-9-1"
  name     = "provider-9-1-web-session"
  scopes   = ["profile", "email"]

  client_credentials {
    client_id = "provider-9-1-client"
    client_secret {
      value = "provider-secret"
    }
  }
}

resource "pingaccess_site" "example" {
  name    = "provider-9-1-example"
  targets = ["localhost:8080"]
}

resource "pingaccess_virtualhost" "example" {
  host = "provider-9-1.example.test"
  port = 443
}

resource "pingaccess_rule" "example" {
  name       = "provider-9-1-rule"
  class_name = "com.pingidentity.pa.policy.CIDRPolicyInterceptor"
  configuration = jsonencode({
    cidrNotation = ["10.0.0.0/8"]
  })
}

resource "pingaccess_access_token_validator" "example" {
  name       = "provider-9-1-validator"
  class_name = "com.pingidentity.pa.accesstokenvalidators.JwksEndpoint"
  configuration = {
    path                 = "/bar"
    subjectAttributeName = "sub"
  }
}

resource "pingaccess_application" "example" {
  application_type    = "Web"
  name                = "provider-9-1-application"
  description         = "Managed by the PingAccess 9.1 provider"
  context_root        = "/example"
  destination         = "Site"
  site_id             = pingaccess_site.example.id
  spa_support_enabled = false
  virtual_host_ids    = [pingaccess_virtualhost.example.id]

  policy {
    web {
      type = "Rule"
      id   = pingaccess_rule.example.id
    }
  }
}

resource "pingaccess_application_resource" "example" {
  application_id = pingaccess_application.example.id
  name           = "api"
  methods        = ["DELETE", "GET", "POST", "PUT"]

  path_patterns {
    pattern = "/api/*"
    type    = "WILDCARD"
  }

  policy {
    web {
      type = "Rule"
      id   = pingaccess_rule.example.id
    }
  }
}

output "pingaccess_version" {
  value = data.pingaccess_version.current.version
}
