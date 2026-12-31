mock_provider "vault" {}

run "limit_yandex_access" {
  command = plan

  assert {
    condition = trimspace(vault_policy.yc.policy) == trimspace(<<-EOT
      path "secrets/data/yandex.cloud/org1/folders/src-infra-dev/account_iam_key" {
        capabilities = ["read"]
      }
    EOT
    )
    error_message = "Allow only the dev folder IAM key read, without access to static storage credentials."
  }
}
