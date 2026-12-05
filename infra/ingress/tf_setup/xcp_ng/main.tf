terraform {
  required_providers {
    xenorchestra = {
      source  = "vatesfr/xenorchestra"
      version = "0.41.0"
    }
  }
}

variable "record" {
  description = "Private DNS record for the LAN ingress guest."
  type = object({
    name    = string
    address = string
  })
}

variable "cloud_init" {
  description = "Shared Xen Linux cloud-init configuration as JSON."
  type        = string
}

data "xenorchestra_template" "lan" {
  name_label = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
}

data "xenorchestra_sr" "lan" {
  name_label = "Local storage"
}

data "xenorchestra_network" "lan" {
  name_label = "Pool-wide network 1"
}

data "xenorchestra_resource_set" "lan" {
  name = "src_infra_ingress"
}

locals {
  mac = join(":", concat(["02"], [
    for octet in range(5) : substr(sha256(var.record.name), octet * 2, 2)
  ]))
}

resource "xenorchestra_vm" "host1" {
  name_label       = var.record.name
  name_description = "DC1 ingress managed by infra/ingress"
  template         = data.xenorchestra_template.lan.id
  resource_set     = data.xenorchestra_resource_set.lan.id
  cpus             = 2
  memory_max       = 2 * 1024 * 1024 * 1024
  memory_min       = 2 * 1024 * 1024 * 1024
  auto_poweron     = true
  power_state      = "Running"
  tags             = ["ingress", "src_infra_ingress"]

  cloud_config = "#cloud-config\n${yamlencode(merge(
    jsondecode(var.cloud_init),
    {
      hostname = var.record.name
      runcmd   = [["systemctl", "enable", "--now", "xe-linux-distribution.service"]]
    },
  ))}"

  cloud_network_config = yamlencode({
    version = 1
    config = [{
      type        = "physical"
      name        = "enX0"
      mac_address = local.mac
      subnets = [{
        type            = "static"
        address         = "${var.record.address}/24"
        gateway         = "192.168.10.1"
        dns_nameservers = ["192.168.10.1"]
      }]
    }]
  })

  network {
    network_id       = data.xenorchestra_network.lan.id
    mac_address      = local.mac
    expected_ip_cidr = "${var.record.address}/32"
  }

  disk {
    sr_id      = data.xenorchestra_sr.lan.id
    name_label = "${var.record.name} boot and data"
    size       = 20 * 1024 * 1024 * 1024
  }

  timeouts {
    create = "20m"
  }
}
