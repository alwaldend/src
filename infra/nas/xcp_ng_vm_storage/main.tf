terraform {
  required_providers {
    truenas = {
      source  = "truenas/truenas"
      version = "1.9.3"
    }
    vault = {
      source  = "hashicorp/vault"
      version = "5.8.0"
    }
  }
}

provider "truenas" {
  insecure = false
}

provider "vault" {
  skip_child_token = true
}

variable "xcp_ng_hosts" {
  description = "XCP-ng host addresses authorized to mount the VM storage exports."
  type        = set(string)
  default     = ["192.168.1.213"]

  validation {
    condition     = length(var.xcp_ng_hosts) > 0 && alltrue([for host in var.xcp_ng_hosts : can(cidrnetmask("${host}/32"))])
    error_message = "Supply at least one XCP-ng host IPv4 address."
  }
}

variable "approle_quota_gib" {
  description = "Maximum size of each AppRole's VM disk dataset in GiB."
  type        = number
  default     = 64

  validation {
    condition     = var.approle_quota_gib > 0 && floor(var.approle_quota_gib) == var.approle_quota_gib
    error_message = "The quota must be a positive whole number of GiB."
  }
}

data "vault_identity_group" "approles" {
  group_name = "approles"
}

data "vault_identity_entity" "approles" {
  for_each  = toset(data.vault_identity_group.approles.member_entity_ids)
  entity_id = each.key
}

locals {
  approle_names = toset([for entity in data.vault_identity_entity.approles : entity.entity_name])
}

data "truenas_dataset" "approle_namespaces" {
  for_each = local.approle_names
  name     = "default/encrypted/approles/${each.key}"

  lifecycle {
    postcondition {
      condition     = self.encrypted && !self.locked
      error_message = "The AppRole namespace must be encrypted and unlocked before provisioning its VM disk dataset."
    }
  }
}

module "approle_disks" {
  for_each = local.approle_names
  source   = "../../../projects/tf_modules/truenas_dataset"
  parent   = data.truenas_dataset.approle_namespaces[each.key].name
  config = {
    name   = "vm_disks"
    access = { src_infra_xcp_ng = "MODIFY" }
    quota  = var.approle_quota_gib * 1024 * 1024 * 1024
    smb = {
      name  = "${each.key}_vm_disks"
      hosts = sort(tolist(var.xcp_ng_hosts))
    }
  }
}
