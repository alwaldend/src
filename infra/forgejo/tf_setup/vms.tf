locals {
  dns      = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
  hostname = "${local.dns.host1.A.name}.alwaldend.com"
  address  = local.dns.host1.A.address
  mac      = join(":", concat(["02"], [for i in range(5) : substr(sha256(local.hostname), i * 2, 2)]))
}

data "xenorchestra_resource_set" "forgejo" {
  name = "src_infra_dc1_forgejo1"
}

module "forgejo" {
  source = "../../../projects/tf_modules/xenorchestra_vm"

  name_label       = local.hostname
  name_description = "Forgejo managed by infra/forgejo/tf_setup"
  template         = data.xenorchestra_template.forgejo.id
  resource_set     = data.xenorchestra_resource_set.forgejo.id
  memory_min_mib   = 4096
  memory_max_mib   = 4096
  tags             = ["forgejo", "src_infra_dc1_forgejo1"]

  cloud_config = "#cloud-config\n${yamlencode(merge(
    jsondecode(file("${path.module}/../../cloud_init/xen_linux.json")),
    { hostname = "host1", fqdn = local.hostname },
  ))}"

  cloud_network_config = yamlencode({
    version = 1
    config = [{
      type        = "physical"
      name        = var.xoa_guest_interface
      mac_address = local.mac
      subnets = [{
        type            = "static"
        address         = "${local.address}/24"
        gateway         = var.gateway
        dns_nameservers = var.dns_servers
      }]
    }]
  })

  network_id  = data.xenorchestra_network.forgejo.id
  mac_address = local.mac

  sr_id = data.xenorchestra_sr.forgejo.id
  data_disks = [
    { name_label = "${local.hostname} forgejo", size_gib = 40 },
    { name_label = "${local.hostname} traefik", size_gib = 5 },
  ]
}
