locals {
  server_ca = file("${path.module}/../../../data/ssl/alwaldend.com/pki_ca_servers.crt")
  authentication = {
    apiVersion = "v1alpha1"
    kind       = "KubeAuthenticationConfig"
    configuration = {
      apiVersion = "apiserver.config.k8s.io/v1"
      kind       = "AuthenticationConfiguration"
      anonymous = {
        enabled    = true
        conditions = [{ path = "/livez" }, { path = "/readyz" }]
      }
      jwt = [{
        issuer = {
          url                  = var.oidc_issuer
          audiences            = [var.oidc_client_id]
          certificateAuthority = local.server_ca
        }
        claimMappings = {
          username = { claim = "sub", prefix = "vault:" }
          groups   = { claim = "groups", prefix = "vault:" }
        }
      }]
    }
  }

  ingress_hosts = yamldecode(file("${path.module}/../../ingress/ansible/inventory.yaml")).ingress.hosts
  api_clients = [
    local.node.address,
    jsondecode(file("${path.module}/../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address,
    jsondecode(file("${path.module}/../../vault/dns/dnsconfig.json")).records.host1.A.address,
    jsondecode(file("${path.module}/../../victoria_metrics/dns/dnsconfig.json")).records.local.A.address,
    split("/", local.ingress_hosts["host1.ingress.alwaldend.com"].wg_ip)[0],
  ]
  api_rule = {
    apiVersion   = "v1alpha1"
    kind         = "NetworkRuleConfig"
    name         = "kubernetes-api"
    portSelector = { protocol = "tcp", ports = [6443] }
    ingress = concat(
      [for address in local.api_clients : { subnet = "${address}/32" }],
      [{ subnet = "10.244.0.0/16" }], # Talos pod network
    )
  }
}
