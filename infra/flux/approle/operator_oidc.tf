locals {
  operator_oidc_name = "flux-operator-oidc"
}

# External Secrets reads the existing Identity client directly from Vault.
resource "vault_kubernetes_auth_backend_role" "operator_oidc" {
  backend                          = vault_auth_backend.operator_issuer.path
  role_name                        = local.operator_oidc_name
  bound_service_account_names      = [local.operator_oidc_name]
  bound_service_account_namespaces = [local.operator_issuer.namespace]
  audience                         = "vault://${local.operator_issuer.namespace}/${local.operator_oidc_name}"
  token_policies                   = [module.src_infra_flux_provider.client_read_policy_name]
  token_no_default_policy          = true
  token_ttl                        = 300
  token_max_ttl                    = 300
}
