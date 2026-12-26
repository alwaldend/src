mock_provider "helm" {}
mock_provider "vault" {}

run "single_node_https" {
  command = plan
  variables {
    kubernetes_ca               = "test"
    operator_oidc_client_id     = "test"
    operator_oidc_client_secret = "test"
  }

  assert {
    condition = (
      !can(yamldecode(one(helm_release.traefik.values)).nodeSelector) &&
      yamldecode(one(helm_release.traefik.values)).ports.websecure.nodePort == 30443 &&
      yamldecode(one(helm_release.traefik.values)).service.spec.type == "NodePort" &&
      yamldecode(one(helm_release.traefik.values)).service.spec.externalTrafficPolicy == "Local"
    )
    error_message = "Traefik must serve the HTTPS NodePort on the sole schedulable node without requiring a worker."
  }

  assert {
    condition = (
      vault_kubernetes_auth_backend_config.operator_issuer.kubernetes_host == "https://flux.alwaldend.com:6443" &&
      vault_kubernetes_auth_backend_config.operator_issuer.issuer == local.kubernetes_endpoint &&
      local.dns_records.ha1.A.address == local.dns_records.controlplane1.A.address &&
      !can(local.dns_records.worker1)
    )
    error_message = "Vault must use the single control plane behind the existing Flux API endpoint."
  }
}
