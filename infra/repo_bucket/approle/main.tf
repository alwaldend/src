data "vault_auth_backend" "approle" {
  path = "approle"
}

data "vault_identity_group" "operators" {
  group_name = "global_admins"
}

module "approle" {
  source                   = "../../../projects/tf_modules/vault_approle"
  name                     = "src_infra_repo_bucket"
  secrets                  = "secrets"
  disable_yc_folder_policy = false
  backend                  = data.vault_auth_backend.approle.path
  backend_accessor         = data.vault_auth_backend.approle.accessor
  member_group_ids         = [data.vault_identity_group.operators.group_id]
}

variable "reader_names" {
  type        = set(string)
  default     = ["src_infra_dev"]
  description = "Vault entity names explicitly approved for read-only repository storage access."
}

data "vault_identity_entity" "reader" {
  for_each    = var.reader_names
  entity_name = each.key
}

resource "vault_policy" "client" {
  for_each = toset(["readers", "global_admins"])
  name     = "${module.approle.name}_${each.key}"
  policy   = <<-EOT
    path "${module.approle.secret_mount}/data/${module.approle.secret_path}/${each.key}" {
      capabilities = ["read"]
    }
  EOT
}

resource "vault_identity_group" "readers" {
  name              = "src_infra_repo_bucket_readers"
  type              = "internal"
  member_entity_ids = [for reader in data.vault_identity_entity.reader : reader.entity_id]
  member_group_ids  = []
  policies          = [vault_policy.client["readers"].name]
}

resource "vault_identity_group" "admins" {
  name              = "src_infra_repo_bucket_admins"
  type              = "internal"
  member_group_ids  = [data.vault_identity_group.operators.group_id]
  member_entity_ids = []
  policies          = [vault_policy.client["global_admins"].name]
}
