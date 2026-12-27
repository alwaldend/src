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
    condition     = try(yamldecode(one(helm_release.instance.values)).forgejoCA == file("../../../data/ssl/alwaldend.com/pki_ca_servers.crt"), false)
    error_message = "Supply the internal HTTPS server CA to the Flux Git source."
  }

  assert {
    condition = try(
      yamldecode(one(helm_release.instance.values)).deploymentTargets == jsondecode(file("../deployment-targets.json")) &&
      contains(yamldecode(one(helm_release.instance.values)).deploymentTargets, "harbor"),
      false
    )
    error_message = "Supply all registered deployment targets, including Harbor, to the FluxInstance release."
  }

  assert {
    condition = (
      local.dns_records.ingress.dsp == ["dc1"] &&
      local.dns_records.ingress.A.name == "ingress.flux" &&
      local.dns_records.ingress.A.address != local.dns_records.ha1.A.address &&
      local.dns_records.operator.dsp == ["global"] &&
      local.dns_records.operator.CNAME.target == "ingress.alwaldend.com." &&
      local.dns_records.operator_dc1.dsp == ["dc1"] &&
      local.dns_records.operator_dc1.CNAME.name == local.operator_hostname &&
      local.dns_records.operator_dc1.CNAME.target == "${local.dns_records.ingress.A.name}.alwaldend.com."
    )
    error_message = "Route the Operator to the public gateway globally and directly to the private ingress in DC1."
  }

  assert {
    condition = (
      module.traefik.service.namespace == "traefik" &&
      module.traefik.service.address == local.dns_records.ingress.A.address &&
      one(module.metallb.pool.addresses) == "${module.traefik.service.address}/32" &&
      one(module.metallb.pool.namespaces) == module.traefik.service.namespace
    )
    error_message = "Reserve only the ingress DNS address for the namespace requesting it through Traefik."
  }

  assert {
    condition = (
      local.operator_hostname == "operator.flux.alwaldend.com" &&
      yamldecode(one(helm_release.operator.values)).web.config.baseURL == "https://${local.operator_hostname}" &&
      yamldecode(one(helm_release.operator.values)).web.config.authentication.oauth2.issuerURL == "${local.vault_url}/v1/identity/oidc/provider/src_infra_flux_provider" &&
      one(yamldecode(one(helm_release.operator.values)).web.ingress.tls).hosts == [local.operator_hostname] &&
      yamldecode(one(helm_release.operator.values)).web.ingress.annotations["cert-manager.io/issuer"] == helm_release.operator_ingress.name
    )
    error_message = "Both views must keep the Operator origin, Vault login and Vault-issued certificate for that hostname."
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
