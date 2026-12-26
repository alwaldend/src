variable "resource_set_inventory" {
  description = "Pool-scoped template, network and optional additional storage assigned to each AppRole."
  type = map(object({
    pool     = string
    template = string
    storage  = optional(string)
    network  = string
  }))
  default = {
    src_infra_dev = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_download = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_flux = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "talos-v1.14.8-nocloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_grafana = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_harbor = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "talos-v1.14.8-nocloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_mlflow = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_opencanary = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_openhands = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_victoria_metrics = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_infra_dc1_forgejo1 = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "fedora44-cloud.templates.xcp-ng.alwaldend.com"
      storage  = "Local storage"
      network  = "Pool-wide network 1"
    }
    src_projects_alwaldend_com = {
      pool     = "host1.xcp-ng.alwaldend.com"
      template = "Generic Linux BIOS"
      network  = "Pool-wide network 1"
    }
  }
}

data "xenorchestra_pool" "inventory" {
  for_each = toset(concat(
    [for inventory in var.resource_set_inventory : inventory.pool],
    [for vm in var.existing_vms : vm.pool],
    [var.approle_storage_pool],
  ))
  name_label = each.key
}

data "xenorchestra_template" "resource_sets" {
  for_each   = var.resource_set_inventory
  name_label = each.value.template
  pool_id    = data.xenorchestra_pool.inventory[each.value.pool].id
}

data "xenorchestra_sr" "resource_sets" {
  for_each   = { for name, inventory in var.resource_set_inventory : name => inventory if inventory.storage != null }
  name_label = each.value.storage
  pool_id    = data.xenorchestra_pool.inventory[each.value.pool].id
}

data "xenorchestra_network" "resource_sets" {
  for_each   = var.resource_set_inventory
  name_label = each.value.network
  pool_id    = data.xenorchestra_pool.inventory[each.value.pool].id
}
