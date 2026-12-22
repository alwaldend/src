terraform {
  required_providers {
    vault = {
      source  = "hashicorp/vault"
      version = "5.8.0"
    }
  }
}

data "vault_auth_backend" "approle" {
  path = "approle"
}

data "vault_identity_group" "operators" {
  group_name = "global_admins"
}

module "approle" {
  source                   = "../../../projects/tf_modules/vault_approle"
  name                     = "src_infra_docker"
  secrets                  = "secrets"
  disable_yc_folder_policy = true
  backend                  = data.vault_auth_backend.approle.path
  backend_accessor         = data.vault_auth_backend.approle.accessor
  member_group_ids         = [data.vault_identity_group.operators.group_id]
}

resource "vault_policy" "writer_read" {
  name = "${module.approle.name}_writer_read"
  policy = jsonencode({
    path = {
      "${module.approle.secret_mount}/data/${module.approle.secret_path}/writer" = {
        capabilities = ["read"]
      }
    }
  })
}

data "vault_identity_entity" "images" {
  entity_name = "src_infra_images"
}

resource "vault_identity_group" "writers" {
  name              = "${module.approle.name}_writers"
  type              = "internal"
  policies          = [vault_policy.writer_read.name]
  member_entity_ids = [data.vault_identity_entity.images.entity_id]
}
