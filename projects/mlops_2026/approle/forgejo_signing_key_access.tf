resource "vault_policy" "forgejo_signing_key_read" {
  name   = "src_projects_mlops_2026_gitlab_forgejo_signing_key_read"
  policy = <<-EOT
    path "secrets/data/alwaldend.com/vault1/approles/src_infra_dc1_forgejo1/commit_signing_public" {
      capabilities = ["read"]
    }
  EOT
}
