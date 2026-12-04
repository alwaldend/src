terraform {
  required_providers {
    external = {
      source = "hashicorp/external"
    }
  }
}

variable "tool" {
  description = "Override the packaged executable path."
  type        = string
  default     = null
}

locals {
  tool = coalesce(var.tool, abspath("${path.module}/../../../tools/xo_config/cmd/xo_config/xo_config_/xo_config"))
}

variable "url" {
  type = string
}

variable "insecure" {
  type = bool
}

variable "host" {
  type = string
}

variable "pool_id" {
  type = string
}

variable "storage" {
  type = map(object({
    name  = string
    share = string
  }))
}

# The pinned XO provider can read SRs but cannot provision them.
resource "terraform_data" "approle_storage" {
  for_each = var.storage
  input = {
    pool  = var.pool_id
    name  = each.value.name
    share = each.value.share
  }

  provisioner "local-exec" {
    interpreter = [local.tool]
    command     = "ensure-smb-storage"
    environment = {
      XOA_URL      = var.url
      XOA_INSECURE = tostring(var.insecure)
      XO_SMB_HOST  = var.host
      XO_SMB_POOL  = self.input.pool
      XO_SMB_SR    = self.input.name
      XO_SMB_SHARE = self.input.share
    }
    quiet = true
  }
}

# Revalidate ownership before using an SR ID in an ACL or resource set.
data "external" "approle_storage" {
  for_each = var.storage
  program  = [local.tool, "find-smb-storage"]
  query = merge(
    terraform_data.approle_storage[each.key].output,
    {
      url      = var.url
      insecure = tostring(var.insecure)
    },
  )
}


output "storage_ids" {
  description = "Verified storage repository IDs keyed by AppRole name."
  value       = { for name, storage in data.external.approle_storage : name => storage.result.id }
}
