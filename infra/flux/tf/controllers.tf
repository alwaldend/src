locals {
  ingress_path = "${path.module}/../../ingress"

  cert_manager = jsondecode(file("${path.module}/../../../third_party/io_cert_manager_cert_manager/artifacts.json"))
  cert_manager_images = {
    for image in jsondecode(file("${path.module}/../../images/defs/cert_manager/images.json")).images : basename(image.repository) => {
      repository = "${local.registry}/${basename(image.repository)}"
      tag        = image.tag
      digest     = image.digest
    }
  }
}

resource "helm_release" "cert_manager" {
  name             = "cert-manager"
  namespace        = "cert-manager"
  create_namespace = true
  repository       = local.helm_repository
  chart            = one(local.cert_manager.charts).name
  version          = one(local.cert_manager.charts).version
  atomic           = true
  wait             = true

  values = [yamlencode({
    crds = {
      enabled = true
    }
    image = local.cert_manager_images["cert-manager-controller"]
    webhook = {
      image = local.cert_manager_images["cert-manager-webhook"]
    }
    cainjector = {
      image = local.cert_manager_images["cert-manager-cainjector"]
    }
    acmesolver = {
      image = local.cert_manager_images["cert-manager-acmesolver"]
    }
    startupapicheck = {
      image = local.cert_manager_images["cert-manager-startupapicheck"]
    }
  })]
}

resource "helm_release" "external_ingress" {
  name             = "discovery"
  namespace        = "infra-ingress-traefik-discovery"
  create_namespace = true
  chart            = "${local.ingress_path}/traefik-discovery.tgz"
  version          = yamldecode(file("${local.ingress_path}/charts/traefik-discovery/Chart.yaml")).version
  atomic           = true
}
