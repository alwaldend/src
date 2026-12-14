terraform {
  required_providers {
    vault = {
      source = "hashicorp/vault"
    }
  }
}

provider "vault" {
  skip_child_token = true
}

data "vault_auth_backend" "approle" {
  path = "approle"
}

data "vault_identity_entity" "operator" {
  entity_name = "simeonwarren"
}

module "members" {
  source = "../members"
  names  = setunion(local.rental_members, local.retiring_members)
}

module "src_infra_vastai_approle" {
  source                   = "../../../projects/tf_modules/vault_approle"
  name                     = "src_infra_vastai"
  member_entity_ids        = [data.vault_identity_entity.operator.entity_id]
  secrets                  = "secrets"
  backend                  = data.vault_auth_backend.approle.path
  backend_accessor         = data.vault_auth_backend.approle.accessor
  disable_yc_folder_policy = true
  policies = concat(
    [for policy in vault_policy.delivery : policy.name],
    [vault_policy.vastai_host_metadata.name, vault_policy.members.name],
  )
}

resource "vault_policy" "delivery" {
  for_each = module.members.destinations
  name     = "src_infra_vastai_${each.key}_delivery"
  policy   = <<-EOT
    path "secrets/data/${each.value}" {
      capabilities = ["create", "read", "update", "delete"]
    }
    path "secrets/metadata/${each.value}" {
      capabilities = ["read", "delete"]
    }
  EOT
}

resource "vault_policy" "members" {
  name   = "src_infra_vastai_members"
  policy = <<-EOT
    path "identity/group/name/${module.members.group_name}" {
      capabilities = ["read"]
    }
    %{for entity in data.vault_identity_entity.rental~}
    path "identity/entity/id/${entity.entity_id}" {
      capabilities = ["read"]
    }
    %{endfor~}
  EOT
}

locals {
  ssh_key_entities = jsondecode(file("${path.module}/../config.json")).ssh_key_entities
}

resource "vault_policy" "vastai_host_metadata" {
  name   = "src_infra_vastai_host_metadata"
  policy = <<-EOT
    %{for name in local.ssh_key_entities~}
    path "identity/entity/name/${name}" {
      capabilities = ["read"]
    }
    %{endfor~}
  EOT

  lifecycle {
    precondition {
      condition     = alltrue([for name in local.ssh_key_entities : can(regex("^[A-Za-z0-9_-]+$", name))])
      error_message = "SSH metadata permissions require exact identity names."
    }
  }
}
