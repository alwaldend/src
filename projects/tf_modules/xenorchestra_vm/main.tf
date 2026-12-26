terraform {
  required_providers {
    xenorchestra = {
      source  = "vatesfr/xenorchestra"
      version = "0.41.0"
    }
  }
}

variable "name_label" {
  type     = string
  nullable = false
}

variable "name_description" {
  type    = string
  default = null
}

variable "template" {
  type     = string
  nullable = false
}

variable "resource_set" {
  type     = string
  nullable = false
}

variable "tags" {
  type    = set(string)
  default = []
}

variable "cpus" {
  type     = number
  default  = 2
  nullable = false

  validation {
    condition     = var.cpus >= 1 && floor(var.cpus) == var.cpus
    error_message = "Supply a positive whole number of vCPUs."
  }
}

variable "memory_max_mib" {
  type     = number
  default  = 4096
  nullable = false

  validation {
    condition     = var.memory_max_mib >= 1 && floor(var.memory_max_mib) == var.memory_max_mib
    error_message = "The maximum must be a positive whole number of MiB."
  }
}

variable "memory_min_mib" {
  description = "Defaults to half the maximum, rounded up. Set equal to the maximum for fixed RAM."
  type        = number
  default     = null

  validation {
    condition = var.memory_min_mib == null ? true : (
      var.memory_min_mib >= 1 &&
      floor(var.memory_min_mib) == var.memory_min_mib &&
      var.memory_min_mib <= var.memory_max_mib
    )
    error_message = "The minimum must be a positive whole number of MiB no greater than the maximum."
  }
}

variable "auto_poweron" {
  type     = bool
  default  = true
  nullable = false
}

variable "power_state" {
  type     = string
  default  = "Running"
  nullable = false
}

variable "cloud_config" {
  type      = string
  default   = null
  sensitive = true
}

variable "cloud_network_config" {
  type    = string
  default = null
}

variable "network_id" {
  type     = string
  nullable = false
}

variable "mac_address" {
  type     = string
  nullable = false
}

variable "expected_ip_cidr" {
  type    = string
  default = null
}

variable "sr_id" {
  description = "Storage repository for the boot disk and, by default, all data disks."
  type        = string
  nullable    = false
}

variable "boot_disk_name_label" {
  type    = string
  default = null
}

variable "boot_disk_size_gib" {
  type     = number
  default  = 20
  nullable = false

  validation {
    condition     = var.boot_disk_size_gib > 0 && floor(var.boot_disk_size_gib) == var.boot_disk_size_gib
    error_message = "Boot disk capacity must be a positive whole number of GiB."
  }
}

variable "data_disks" {
  description = "Additional disks in Xen device order, starting at xvdb."
  type = list(object({
    name_label = string
    size_gib   = number
    sr_id      = optional(string)
  }))
  default  = []
  nullable = false

  validation {
    condition     = alltrue([for disk in var.data_disks : disk.size_gib > 0 && floor(disk.size_gib) == disk.size_gib])
    error_message = "Each data disk capacity must be a positive whole number of GiB."
  }
}

locals {
  mib = 1024 * 1024
  gib = 1024 * local.mib
}

resource "xenorchestra_vm" "this" {
  name_label           = var.name_label
  name_description     = var.name_description
  template             = var.template
  resource_set         = var.resource_set
  tags                 = var.tags
  cpus                 = var.cpus
  memory_min           = coalesce(var.memory_min_mib, ceil(var.memory_max_mib / 2)) * local.mib
  memory_max           = var.memory_max_mib * local.mib
  auto_poweron         = var.auto_poweron
  power_state          = var.power_state
  cloud_config         = var.cloud_config
  cloud_network_config = var.cloud_network_config

  network {
    network_id       = var.network_id
    mac_address      = var.mac_address
    expected_ip_cidr = var.expected_ip_cidr
  }

  disk {
    sr_id      = var.sr_id
    name_label = coalesce(var.boot_disk_name_label, "${var.name_label} boot")
    size       = var.boot_disk_size_gib * local.gib
  }

  dynamic "disk" {
    for_each = var.data_disks
    content {
      sr_id      = coalesce(disk.value.sr_id, var.sr_id)
      name_label = disk.value.name_label
      size       = disk.value.size_gib * local.gib
    }
  }

  timeouts {
    create = "20m"
  }
}

output "id" {
  value = xenorchestra_vm.this.id
}

output "disks" {
  value = xenorchestra_vm.this.disk
}
