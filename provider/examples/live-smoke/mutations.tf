locals {
  mutate = var.enable_mutations ? 1 : 0
}

resource "pingaccess_shared_secret" "smoke" {
  count = local.mutate
  # PingAccess requires exactly 22 alphanumeric characters. A deterministic
  # hash keeps the value stable across plans while remaining prefix-specific.
  secret = "PA${substr(sha256(var.test_prefix), 0, 20)}"
}

resource "pingaccess_virtualhost" "smoke" {
  count = local.mutate
  host  = "${var.test_prefix}.example.test"
  port  = 443
}

resource "pingaccess_site" "smoke" {
  count   = local.mutate
  name    = "${var.test_prefix}-site"
  targets = ["localhost:8080"]
}

resource "pingaccess_rule" "smoke" {
  count      = local.mutate
  name       = "${var.test_prefix}-rule"
  class_name = "com.pingidentity.pa.policy.CIDRPolicyInterceptor"
  configuration = jsonencode({
    cidrNotation = "10.0.0.0/8"
  })
}

resource "pingaccess_application" "smoke" {
  count            = local.mutate
  application_type = "Web"
  name             = "${var.test_prefix}-application"
  context_root     = "/${var.test_prefix}"
  destination      = "Site"
  site_id          = pingaccess_site.smoke[0].id
  virtual_host_ids = [pingaccess_virtualhost.smoke[0].id]

  policy {
    web {
      type = "Rule"
      id   = pingaccess_rule.smoke[0].id
    }
  }
}

resource "pingaccess_agent" "smoke" {
  count             = local.mutate
  name              = "${var.test_prefix}-agent"
  hostname          = var.agent_hostname
  port              = var.agent_port
  shared_secret_ids = [tonumber(pingaccess_shared_secret.smoke[0].id)]
}
