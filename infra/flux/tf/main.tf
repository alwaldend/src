terraform {
  required_providers {
    kustomization = {
      source  = "kbst/kustomization"
      version = "0.9.8"
    }
  }
}

variable "kubernetes_ca" {
  type        = string
  description = "PEM certificate authority published by Flux cluster setup."
}

variable "kubernetes_token" {
  type        = string
  description = "Short-lived Vault OIDC ID token for the Flux Kubernetes API."
  sensitive   = true
  ephemeral   = true
}

locals {
  records  = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
  endpoint = "https://${local.records.ha1.A.name}.alwaldend.com:6443"
}

provider "kustomization" {
  kubeconfig_raw = jsonencode({
    apiVersion = "v1"
    kind       = "Config"
    clusters = [{
      name = "flux"
      cluster = {
        server                       = local.endpoint
        "certificate-authority-data" = base64encode(var.kubernetes_ca)
      }
    }]
    users = [{
      name = "vault"
      user = { token = var.kubernetes_token }
    }]
    contexts = [{
      name    = "flux"
      context = { cluster = "flux", user = "vault" }
    }]
    "current-context" = "flux"
  })
}

data "kustomization_build" "bootstrap" {
  path = "${path.module}/manifests/infra/flux/bootstrap"
}

locals {
  # The provider groups FluxInstance with its operator and CA.
  instances = {
    for id, manifest in data.kustomization_build.bootstrap.manifests :
    id => manifest if jsondecode(manifest).kind == "FluxInstance"
  }
}

resource "kustomization_resource" "prerequisites" {
  for_each = data.kustomization_build.bootstrap.ids_prio[0]
  manifest = data.kustomization_build.bootstrap.manifests[each.key]
}

resource "kustomization_resource" "operator" {
  for_each = setsubtract(data.kustomization_build.bootstrap.ids_prio[1], keys(local.instances))
  manifest = data.kustomization_build.bootstrap.manifests[each.key]
  wait     = true

  depends_on = [kustomization_resource.prerequisites]
}

resource "kustomization_resource" "instance" {
  for_each = local.instances
  manifest = each.value

  depends_on = [kustomization_resource.operator]
}
