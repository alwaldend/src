mock_provider "vault" {}

run "read_operator_client" {
  command = plan

  assert {
    condition = yamldecode(file("../kustomization/external-secrets/operator/vault.yaml")).spec.provider.auth.kubernetes == {
      mountPath = vault_kubernetes_auth_backend_role.operator_oidc.backend
      role      = vault_kubernetes_auth_backend_role.operator_oidc.role_name
      serviceAccountRef = {
        name = one(vault_kubernetes_auth_backend_role.operator_oidc.bound_service_account_names)
        audiences = [
          vault_kubernetes_auth_backend_role.operator_oidc.audience,
          "https://${jsondecode(file("../dns/dnsconfig.json")).records.ha1.A.name}.alwaldend.com:6443",
        ]
      }
    }
    error_message = "The Vault login must match the service account and audience used by External Secrets."
  }

  assert {
    condition = (
      one(vault_kubernetes_auth_backend_role.operator_oidc.bound_service_account_namespaces) == "flux-system" &&
      vault_kubernetes_auth_backend_role.operator_oidc.token_no_default_policy &&
      one(vault_kubernetes_auth_backend_role.operator_oidc.token_policies) == module.src_infra_flux_provider.client_read_policy_name &&
      vault_kubernetes_auth_backend_role.operator_oidc.token_max_ttl <= 300
    )
    error_message = "Grant only short-lived access to the Operator OIDC client."
  }
}
