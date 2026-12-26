locals {
  ingress_ip        = local.dns_records.ingress.A.address
  traefik_namespace = "traefik"
  traefik_image     = one(jsondecode(file("${path.module}/../../images/defs/traefik/images.json")).images)
}

module "metallb" {
  source          = "../../../projects/tf_modules/helm_metallb"
  helm_repository = local.helm_repository
  images          = jsondecode(file("${path.module}/../../images/defs/metallb/images.json")).images
  single_node     = true
  addresses       = ["${local.ingress_ip}/32"]
  namespaces      = [local.traefik_namespace]
}

module "traefik" {
  source           = "../../../projects/tf_modules/helm_traefik"
  helm_repository  = local.helm_repository
  namespace        = local.traefik_namespace
  load_balancer_ip = local.ingress_ip
  image = {
    registry   = local.mirror_host
    repository = "${local.mirror_owner}/${basename(local.traefik_image.repository)}"
    tag        = local.traefik_image.tag
    digest     = local.traefik_image.digest
  }

  depends_on = [module.metallb]
}
