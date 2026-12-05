terraform {
  required_providers {
    yandex = {
      source  = "yandex-cloud/yandex"
      version = "0.203.0"
    }
    routeros = {
      source  = "terraform-routeros/routeros"
      version = "1.99.1"
    }
    xenorchestra = {
      source  = "vatesfr/xenorchestra"
      version = "0.41.0"
    }
  }
}

provider "yandex" {}

provider "routeros" {}

module "yc" {
  source = "./yc"

  cloud_init        = file("${path.module}/../../cloud_init/assets/cloud_init.yaml")
  ingress_hosts     = yamldecode(file("${path.module}/../ansible/inventory.yaml")).ingress.hosts
  folder_id         = var.folder_id
  image_signed_url  = var.image_signed_url
  wg_public_keys    = var.wg_public_keys
  wg_private_keys   = var.wg_private_keys
  wg_preshared_keys = var.wg_preshared_keys
}

module "xcp_ng" {
  source = "./xcp_ng"

  record     = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records.host1_dc1.A
  cloud_init = file("${path.module}/../../cloud_init/xen_linux.json")
}

output "vpc" {
  value = module.yc.vpc
}
