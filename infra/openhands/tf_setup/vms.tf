locals {
  dns    = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
  server = var.vms["server"]

  hostnames = { for name, vm in var.vms : name => "${local.dns[vm.dns_key].A.name}.alwaldend.com" }
  vms = {
    for name, vm in var.vms : name => {
      hostname = local.hostnames[name]
      mac = join(":", concat(["02"], [
        for i in range(5) : substr(sha256(local.hostnames[name]), i * 2, 2)
      ]))
      address = local.dns[vm.dns_key].A.address
    }
  }
}

module "openhands" {
  source   = "../../../projects/tf_modules/xenorchestra_vm"
  for_each = var.vms

  name_label       = local.vms[each.key].hostname
  name_description = each.value.description
  template         = data.xenorchestra_template.openhands.id
  resource_set     = data.xenorchestra_resource_set.openhands.id
  cpus             = each.value.cpus
  memory_min_mib   = each.value.memory_bytes / (1024 * 1024)
  memory_max_mib   = each.value.memory_bytes / (1024 * 1024)
  tags             = each.value.tags

  cloud_config = "#cloud-config\n${yamlencode(merge(
    jsondecode(file("${path.module}/../../cloud_init/xen_linux.json")),
    { hostname = split(".", local.vms[each.key].hostname)[0], fqdn = local.vms[each.key].hostname },
  ))}"

  cloud_network_config = yamlencode({
    version = 1
    config = [{
      type        = "physical"
      name        = var.xoa_guest_interface
      mac_address = local.vms[each.key].mac
      subnets = [{
        type            = "static"
        address         = "${local.vms[each.key].address}/24"
        gateway         = var.gateway
        dns_nameservers = var.dns_servers
      }]
    }]
  })

  network_id  = data.xenorchestra_network.openhands.id
  mac_address = local.vms[each.key].mac

  sr_id              = data.xenorchestra_sr.openhands.id
  boot_disk_size_gib = each.value.disk_bytes / (1024 * 1024 * 1024)
}

output "vm_addresses" {
  description = "Static addresses of the created OpenHands VMs keyed by component."
  value       = { for name, vm in local.vms : name => vm.address }
}

output "vm_hostnames" {
  description = "Fully qualified hostnames of the created OpenHands VMs keyed by component."
  value       = { for name, vm in local.vms : name => vm.hostname }
}
