locals {
  flux_path     = jsondecode(file("${path.module}/../../../projects/tf_modules/talos_cluster_xcpng/flux.json"))
  targets       = yamldecode(file("${path.module}/../sync/deployers/kustomization.yaml")).resources
  ingress_hosts = yamldecode(file("${path.module}/../../ingress/ansible/inventory.yaml")).ingress.hosts
  target_subnets = [
    for target in local.targets :
    "${jsondecode(file("${path.module}/../../${target}/dns/dnsconfig.json")).records.controlplane1.A.address}/32"
  ]
  kubernetes_api = {
    issuer_discovery = length(local.targets) > 0
    vault_oidc = {
      issuer   = var.oidc_issuer
      audience = var.oidc_client_id
    }
    allowed_subnets = concat(local.target_subnets, [
      "${local.node.address}/32",
      "${jsondecode(file("${path.module}/../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address}/32",
      "${jsondecode(file("${path.module}/../../vault/dns/dnsconfig.json")).records.host1.A.address}/32",
      "${jsondecode(file("${path.module}/../../victoria_metrics/dns/dnsconfig.json")).records.local.A.address}/32",
      "${split("/", local.ingress_hosts["host1.ingress.alwaldend.com"].wg_ip)[0]}/32",
      "10.244.0.0/16", # Talos pod network
    ])
  }
}

# Vault uses the issuer's short-lived token for TokenReview.
resource "vault_kubernetes_auth_backend_config" "operator_issuer" {
  backend              = jsondecode(file("${path.module}/../operator-issuer.json")).vaultAuth
  issuer               = local.endpoint
  kubernetes_host      = local.endpoint
  kubernetes_ca_cert   = module.cluster.kubernetes_ca
  disable_local_ca_jwt = true
}

# Only the public discovery metadata is readable by managed clusters.
resource "vault_kv_secret_v2" "flux_issuer" {
  mount = local.flux_path.mount
  name  = local.flux_path.name
  data_json = jsonencode({
    issuer        = local.endpoint
    address       = local.node.address
    kubernetes_ca = module.cluster.kubernetes_ca
  })
}
