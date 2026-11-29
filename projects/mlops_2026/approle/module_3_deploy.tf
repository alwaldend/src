resource "vault_policy" "module_3_deploy_key_read" {
  name   = "src_projects_mlops_2026_gitlab_module_3_deploy_key_read"
  policy = <<-EOT
    path "secrets/data/alwaldend.com/vault1/approles/src_projects_mlops_2026_gitlab/module_3/deploy_ssh" {
      capabilities = ["read"]
    }
    path "secrets/metadata/alwaldend.com/vault1/approles/src_projects_mlops_2026_gitlab/module_3/deploy_ssh" {
      capabilities = ["read"]
    }
  EOT
}

resource "vault_identity_group" "module_3_deploy_key_readers" {
  name             = "src_projects_mlops_2026_gitlab_module_3_deploy_key_readers"
  type             = "internal"
  member_group_ids = [data.vault_identity_group.operators.group_id]
  policies         = [vault_policy.module_3_deploy_key_read.name]
}
