resource "vault_policy" "bot_ssh_key_read" {
  name   = "src_projects_mlops_2026_gitlab_bot_ssh_key_read"
  policy = <<-EOT
    path "identity/entity/name/simeonwarrenbot" {
      capabilities = ["read"]
    }
  EOT
}
