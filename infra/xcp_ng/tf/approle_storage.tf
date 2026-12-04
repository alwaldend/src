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

# The pinned XO provider can read SRs but cannot provision them.
resource "terraform_data" "approle_storage" {
  for_each = local.approle_storage_names
  input = {
    pool  = local.approle_storage_pool_id
    name  = each.value
    share = "//nas.alwaldend.com/${each.value}"
  }

  provisioner "local-exec" {
    interpreter = [local.xo_config_binary]
    command     = "ensure-smb-storage"
    environment = {
      XOA_URL      = var.xoa_url
      XOA_INSECURE = tostring(var.xoa_insecure)
      XO_SMB_HOST  = var.approle_storage_host
      XO_SMB_POOL  = self.input.pool
      XO_SMB_SR    = self.input.name
      XO_SMB_SHARE = self.input.share
    }
    quiet = true
  }
}

# Revalidate ownership before using an SR ID in an ACL or resource set.
data "external" "approle_storage" {
  for_each = local.approle_storage_names
  program  = [local.xo_config_binary, "find-smb-storage"]
  query = merge(
    terraform_data.approle_storage[each.key].output,
    {
      url      = var.xoa_url
      insecure = tostring(var.xoa_insecure)
    },
  )
}

resource "xenorchestra_acl" "approle_storage_owner" {
  for_each = {
    for name, entity in local.entities_by_name : name => entity
    if contains(keys(local.oidc_users), entity.entity_id)
  }
  subject = local.oidc_users[each.value.entity_id]
  object  = data.external.approle_storage[each.key].result.id
  action  = "admin"

  lifecycle {
    create_before_destroy = true
  }
}
