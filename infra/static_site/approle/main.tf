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

module "approle" {
  source           = "../../../projects/tf_modules/vault_approle"
  name             = "src_infra_static_site"
  member_group_ids = [data.vault_identity_group.operators.group_id]
  secrets          = "secrets"
  backend          = data.vault_auth_backend.approle.path
  backend_accessor = data.vault_auth_backend.approle.accessor
}
