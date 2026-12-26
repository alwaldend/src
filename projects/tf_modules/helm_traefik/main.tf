terraform {
  required_providers {
    helm = {
      source  = "hashicorp/helm"
      version = "3.3.0"
    }
  }
}

variable "helm_repository" {
  description = "Helm repository serving the pinned Traefik chart."
  type        = string
}

variable "image" {
  description = "Mirrored Traefik image and upstream tag and digest."
  type = object({
    registry   = string
    repository = string
    tag        = string
    digest     = string
  })
}

variable "namespace" {
  description = "Namespace permitted to request the load balancer address."
  type        = string
  default     = "traefik"
}

variable "load_balancer_ip" {
  description = "Address reserved for the HTTPS Service in a MetalLB pool."
  type        = string
}

locals {
  chart = one(jsondecode(file("${path.module}/../../../third_party/io_traefik_traefik/artifacts.json")).charts)
}

resource "helm_release" "traefik" {
  name             = "traefik"
  namespace        = var.namespace
  create_namespace = true
  repository       = var.helm_repository
  chart            = local.chart.name
  version          = local.chart.version
  atomic           = true
  wait             = true

  values = [yamlencode({
    image = {
      registry   = var.image.registry
      repository = var.image.repository
      tag        = "${var.image.tag}@${var.image.digest}"
    }
    ports = { web = null }
    service = {
      annotations = { "metallb.io/loadBalancerIPs" = var.load_balancer_ip }
      spec = {
        type                          = "LoadBalancer"
        allocateLoadBalancerNodePorts = false
        externalTrafficPolicy         = "Cluster"
      }
    }
  })]
}

output "service" {
  description = "Traefik namespace and requested HTTPS address."
  value = {
    namespace = helm_release.traefik.namespace
    address   = var.load_balancer_ip
  }
}
