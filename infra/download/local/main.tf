terraform {
  required_providers {
    xenorchestra = {
      source  = "vatesfr/xenorchestra"
      version = "0.41.0"
    }
  }
}

provider "xenorchestra" {
  url = "wss://xoa.xcp-ng.alwaldend.com"
}

variable "template_name" {
  type    = string
  default = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
}

variable "storage_name" {
  type    = string
  default = "Local storage"
}

variable "network_name" {
  type    = string
  default = "Pool-wide network 1"
}

data "xenorchestra_template" "download" { name_label = var.template_name }
data "xenorchestra_sr" "download" { name_label = var.storage_name }
data "xenorchestra_network" "download" { name_label = var.network_name }
data "xenorchestra_resource_set" "download" { name = "src_infra_download" }

locals {
  records  = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
  address  = local.records.host_dc1.A.address
  hostname = "${local.records.host_dc1.A.name}.alwaldend.com"
  mac      = join(":", concat(["02"], [for i in range(5) : substr(sha256(local.hostname), i * 2, 2)]))
}

module "download" {
  source = "../../../projects/tf_modules/xenorchestra_vm/protected"

  name_label       = local.hostname
  name_description = "Static hosting managed by infra/download/local"
  template         = data.xenorchestra_template.download.id
  resource_set     = data.xenorchestra_resource_set.download.id
  memory_min_mib   = 2048
  memory_max_mib   = 2048
  tags             = ["download", "src_infra_download"]

  cloud_config = "#cloud-config\n${yamlencode(merge(
    jsondecode(file("${path.module}/../../cloud_init/xen_linux.json")),
    { hostname = "download-local", fqdn = local.hostname },
  ))}"
  cloud_network_config = yamlencode({
    version = 1
    config = [{
      type = "physical", name = "enX0", mac_address = local.mac
      subnets = [{
        type    = "static", address = "${local.address}/24"
        gateway = "192.168.10.1", dns_nameservers = ["192.168.10.1"]
      }]
    }]
  })

  network_id  = data.xenorchestra_network.download.id
  mac_address = local.mac

  sr_id = data.xenorchestra_sr.download.id
  data_disks = [
    { name_label = "${local.hostname} content", size_gib = 100 },
  ]
}

output "address" { value = local.address }
output "hostname" { value = local.hostname }
