terraform {
  required_providers {
    helm = {
      source  = "hashicorp/helm"
      version = "3.3.0"
    }
  }
}

variable "helm_repository" {
  description = "Helm repository serving the pinned MetalLB chart."
  type        = string
}

variable "images" {
  description = "Controller and speaker pins from the MetalLB image inventory."
  type = list(object({
    repository = string
    tag        = string
    digest     = string
  }))
}

variable "addresses" {
  description = "Reserved CIDRs or address ranges for the layer 2 pool."
  type        = list(string)
}

variable "namespaces" {
  description = "Namespaces allowed to request addresses from the pool."
  type        = list(string)
}

variable "single_node" {
  description = "Allow the only control plane to advertise despite its exclusion label and disable speaker gossip."
  type        = bool
  default     = false
}

locals {
  helm_charts       = "${path.module}/../../helm_charts"
  metallb_path      = "${path.module}/../../../third_party/io_metallb_metallb"
  metallb_chart     = one(jsondecode(file("${local.metallb_path}/artifacts.json")).charts)
  metallb_namespace = "metallb-system"
  metallb_images = {
    for image in var.images :
    basename(image.repository) => "${image.tag}@${image.digest}"
  }
  pool = {
    addresses  = var.addresses
    namespaces = var.namespaces
  }
}

resource "helm_release" "namespace" {
  name           = "metallb-namespace"
  namespace      = "kube-system"
  take_ownership = false
  chart          = "${local.helm_charts}/privileged-namespace.tgz"
  version        = yamldecode(file("${local.helm_charts}/charts/privileged-namespace/Chart.yaml")).version
  atomic         = true
  values         = [yamlencode({ fullnameOverride = local.metallb_namespace })]
}

resource "helm_release" "metallb" {
  name       = "metallb"
  namespace  = local.metallb_namespace
  repository = var.helm_repository
  chart      = local.metallb_chart.name
  version    = local.metallb_chart.version
  skip_crds  = false
  atomic     = true
  wait       = true

  values = [
    file("${local.metallb_path}/values.yaml"),
    yamlencode({
      controller = { image = { tag = local.metallb_images.controller } }
      speaker = {
        image           = { tag = local.metallb_images.speaker }
        ignoreExcludeLB = var.single_node
        memberlist      = { enabled = !var.single_node }
      }
    }),
  ]

  depends_on = [helm_release.namespace]
}

# Helm must discover the CRDs and reach the webhook before creating the pool.
resource "helm_release" "pool" {
  name      = "ingress"
  namespace = helm_release.metallb.namespace
  chart     = "${local.helm_charts}/metallb-l2.tgz"
  version   = yamldecode(file("${local.helm_charts}/charts/metallb-l2/Chart.yaml")).version
  atomic    = true

  values = [yamlencode(local.pool)]
}

output "pool" {
  description = "Configured address ranges and namespaces eligible to request them."
  value       = local.pool
  depends_on  = [helm_release.pool]
}
