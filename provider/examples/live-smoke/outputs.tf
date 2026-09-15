output "pingaccess_version" {
  value = data.pingaccess_version.live.version
}

output "descriptor_count" {
  value = data.pingaccess_descriptors.rules.item_count
}

output "rule_descriptor_types" {
  description = "Rule plugin types reported by this PingAccess instance."
  value       = [for item in jsondecode(data.pingaccess_descriptors.rules.items) : try(item.type, item.className)]
}

output "key_pair_count" {
  value = data.pingaccess_key_pairs.inventory.item_count
}

output "replica_admin_ids" {
  description = "Replica-admin IDs available for the optional configuration-file read."
  value = [for item in try(
    jsondecode(nonsensitive(data.pingaccess_admin_replicas.live.data)).items,
    [],
  ) : tostring(item.id)]
}

output "engine_count" {
  value = data.pingaccess_engine_status.live.engine_count
}

output "mutation_resource_ids" {
  value = var.enable_mutations ? {
    shared_secret = pingaccess_shared_secret.smoke[0].id
    virtualhost   = pingaccess_virtualhost.smoke[0].id
    site          = pingaccess_site.smoke[0].id
    rule          = pingaccess_rule.smoke[0].id
    application   = pingaccess_application.smoke[0].id
    agent         = pingaccess_agent.smoke[0].id
  } : {}
  sensitive = true
}
