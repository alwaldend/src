terraform {
  required_providers {
    vastai = {
      source  = "alwaldend/vastai"
      version = "0.0.0-dev"
    }
  }
}

provider "vastai" {}

locals {
  release = jsondecode(file("${path.module}/../image/images.json"))
  disk_gb = 100
}

module "offer" {
  source            = "../../../projects/tf_modules/vastai_offer"
  disk_gb           = local.disk_gb
  direct_port_count = 1
}

resource "vastai_instance" "blender" {
  offer_id      = module.offer.id
  image         = one([for tag in local.release.tags : tag if startswith(tag, "docker.io/")])
  disk_gb       = local.disk_gb
  label         = "src_infra_blender"
  runtype       = "ssh_direct"
  wait_for_ip   = true
  wait_for_port = "22/tcp"

  lifecycle {
    # A new marketplace offer must not replace a running render.
    ignore_changes = [offer_id]
  }
}

output "instance_id" {
  value = vastai_instance.blender.id
}

output "ssh_host" {
  value = vastai_instance.blender.public_ip
}

output "ssh_port" {
  value = try(vastai_instance.blender.mapped_ports["22/tcp"], null)
}
