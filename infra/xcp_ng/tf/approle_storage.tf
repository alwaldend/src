variable "approle_storage_pool" {
  description = "Physical pool that owns the dedicated AppRole storage repositories."
  type        = string
  default     = "host1.xcp-ng.alwaldend.com"
}

variable "approle_storage_host" {
  description = "XCP-ng host used to create the shared AppRole storage repositories."
  type        = string
  default     = "host1.xcp-ng.alwaldend.com"
}

locals {
  approle_storage_names = {
    for name in keys(local.entities_by_name) : name => "${name}_vm_disks"
  }
  approle_storage_pool_id = data.xenorchestra_pool.inventory[var.approle_storage_pool].id
}

module "approle_storage" {
  source = "../../../projects/tf_modules/xenorchestra_approle_storage"

  url      = var.xoa_url
  insecure = var.xoa_insecure
  host     = var.approle_storage_host
  pool_id  = local.approle_storage_pool_id
  storage = {
    for name, storage_name in local.approle_storage_names : name => {
      name  = storage_name
      share = "//nas.alwaldend.com/${storage_name}"
    }
  }
}

resource "xenorchestra_acl" "approle_storage_owner" {
  for_each = {
    for name, entity in local.entities_by_name : name => entity
    if contains(keys(local.oidc_users), entity.entity_id)
  }
  subject = local.oidc_users[each.value.entity_id]
  object  = module.approle_storage.storage_ids[each.key]
  action  = "admin"

  lifecycle {
    create_before_destroy = true
  }
}
