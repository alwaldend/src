variable "context" {
  type = object({
    secrets           = string
    backend           = string
    backend_accessor  = string
    member_entity_ids = list(string)
  })
  description = "Vault mounts and operator identities supplied by the owning stage"
}

locals {
  name = "src_projects_activitywatch_ingester_android"
}

module "dns" {
  source  = "../../dns_access"
  name    = local.name
  secrets = var.context.secrets
  views   = ["global"]
}

module "approle" {
  source                   = "../../../../../projects/tf_modules/vault_approle"
  name                     = local.name
  secrets                  = var.context.secrets
  backend                  = var.context.backend
  backend_accessor         = var.context.backend_accessor
  member_entity_ids        = var.context.member_entity_ids
  disable_yc_folder_policy = true
  policies                 = [module.dns.policy_name]
  transit_signing = {
    mount           = "transit/default"
    certificate_key = "apk_signing_certificate"
    hash_algorithms = ["sha2-256", "sha2-512"]
  }
}

output "entity_id" {
  description = "DNS owner AppRole entity id"
  value       = module.approle.entity_id
}
