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

locals {
  writers = {
    blender       = "src/data/blender"
    website       = "src/projects/alwaldend.com"
    ci_platform   = "src/projects/ci_platform"
    comfyui_tools = "src/projects/comfyui_tools"
    prompt_week   = "src/projects/media/another_week_in_the_prompt_factory"
    reimu_fumo    = "src/projects/media/reimu_fumo"
    tubes         = "src/projects/media/series_of_tubes"
    mlops         = "src/projects/mlops_2026"
    qt_gui        = "src/projects/useless_qt_gui"
    books         = "src/users/simeonwarren/books"
  }
}

resource "vault_policy" "writer" {
  for_each = local.writers
  name     = "src_repo_writer_${each.key}_upload"
  policy   = <<-EOT
    path "secrets/data/alwaldend.com/vault1/approles/src_infra_repo_bucket/writers/${each.key}" { capabilities = ["read"] }
  EOT
}

# Upload identities need no folder, general KV namespace or shared-secret policies.
resource "vault_identity_entity" "writer" {
  for_each = local.writers
  name     = "src_repo_writer_${each.key}"
  metadata = { repo_bucket_prefix = each.value }
}

resource "vault_identity_entity_alias" "writer" {
  for_each       = vault_identity_entity.writer
  name           = each.value.name
  mount_accessor = data.vault_auth_backend.approle.accessor
  canonical_id   = each.value.id
}

resource "vault_approle_auth_backend_role" "writer" {
  for_each           = vault_identity_entity_alias.writer
  backend            = data.vault_auth_backend.approle.path
  role_name          = each.value.name
  role_id            = each.value.name
  secret_id_num_uses = 1
  secret_id_ttl      = 300
  token_ttl          = 600
  token_max_ttl      = 600
  token_policies     = [vault_policy.writer[each.key].name]
}

resource "vault_policy" "bootstrap" {
  name   = "src_repo_writer_bootstrap"
  policy = <<-EOT
    %{for role in vault_approle_auth_backend_role.writer~}
    path "auth/${role.backend}/role/${role.role_name}/secret-id" { capabilities = ["update"] }
    path "auth/${role.backend}/role/${role.role_name}/secret-id-accessor/destroy" { capabilities = ["update"] }
    %{endfor~}
  EOT
}

resource "vault_identity_group" "bootstrap" {
  name             = "src_repo_writer_bootstrap"
  type             = "internal"
  member_group_ids = [data.vault_identity_group.operators.group_id]
  policies         = [vault_policy.bootstrap.name]
}

resource "vault_identity_group" "writers" {
  name              = "src_infra_repo_bucket_writers"
  type              = "internal"
  member_entity_ids = [for writer in vault_identity_entity.writer : writer.id]
}

resource "vault_policy" "writer_discovery" {
  name   = "src_infra_repo_bucket_writer_discovery"
  policy = <<-EOT
    path "identity/group/name/${vault_identity_group.writers.name}" { capabilities = ["read"] }
    %{for writer in vault_identity_entity.writer~}
    path "identity/entity/id/${writer.id}" { capabilities = ["read"] }
    %{endfor~}
  EOT
}

resource "vault_identity_group" "writer_discovery" {
  name              = "src_infra_repo_bucket_writer_discovery"
  type              = "internal"
  member_entity_ids = [module.approle.entity_id]
  policies          = [vault_policy.writer_discovery.name]
}
