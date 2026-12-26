locals {
  kubernetes_api = {
    vault_oidc = {
      issuer   = var.oidc_issuer
      audience = var.oidc_client_id
    }
    allowed_subnets = [
      "${local.node.address}/32",
      "${jsondecode(file("${path.module}/../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address}/32",
      "10.244.0.0/16", # Talos pod network
    ]
  }
}
