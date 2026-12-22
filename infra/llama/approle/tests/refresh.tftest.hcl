mock_provider "vault" {}

run "read_only_server_mount" {
  command = plan

  assert {
    condition = regexall("(?s)path \"sys/mounts[^}]+}", vault_policy.web_login_lifecycle.policy) == tolist([trimspace(<<-EOT
      path "sys/mounts/${local.tls.backend}" {
        capabilities = ["read"]
      }
    EOT
    )])
    error_message = "The deployment identity needs read-only access to exactly the server PKI mount metadata."
  }

  assert {
    condition     = !strcontains(vault_policy.web_login_read.policy, "sys/mounts") && !strcontains(vault_policy.web_login_read.policy, local.tls.backend)
    error_message = "Web login readers must not receive PKI access."
  }
}
