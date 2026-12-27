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

data "vault_identity_group" "operators" {
  group_name = "global_admins"
}

locals {
  name = "src_infra_email"
}

module "dns" {
  source  = "../../vault/tf/dns_access"
  name    = local.name
  secrets = "secrets"
  views   = ["dc1", "global"]
}

module "approle" {
  source                   = "../../../projects/tf_modules/vault_approle"
  name                     = local.name
  policies                 = [module.dns.policy_name]
  disable_yc_folder_policy = true
  member_group_ids         = [data.vault_identity_group.operators.group_id]
  secrets                  = "secrets"
  backend                  = data.vault_auth_backend.approle.path
  backend_accessor         = data.vault_auth_backend.approle.accessor
}
