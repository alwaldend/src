data "vault_auth_backend" "approle" {
  path = "approle"
}

data "vault_identity_group" "operators" {
  group_name = "global_admins"
}

module "approle" {
  source                   = "../../tf_modules/vault_approle"
  name                     = "src_projects_mlops_2026_gitlab"
  secrets                  = "secrets"
  backend                  = data.vault_auth_backend.approle.path
  backend_accessor         = data.vault_auth_backend.approle.accessor
  member_group_ids         = [data.vault_identity_group.operators.group_id]
  policies                 = [vault_policy.bot_ssh_key_read.name, vault_policy.forgejo_signing_key_read.name]
  disable_yc_folder_policy = true
}
