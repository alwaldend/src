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

variable "boot_image_sha256" {
  type = string
}

variable "storage_repository_id" {
  type = string
}

variable "network_id" {
  type = string
}

variable "template_id" {
  type = string
}

variable "resource_set_id" {
  type = string
}

variable "state_label" {
  type = string
}

variable "state_marker" {
  type = string
}

variable "state_marker_file" {
  type = string
}

variable "acme_eab_path" {
  type = string
}

data "external" "boot_image" {
  program = [local.tool, "find-boot-vhd"]
  query = {
    sr     = var.storage_repository_id
    sha256 = var.boot_image_sha256
  }
}

# The XO provider exposes a VM disk's VDI ID as a read-only field.
resource "terraform_data" "image_vm" {
  triggers_replace = {
    boot_disk_id = data.external.boot_image.result.boot_disk_id
    sha256       = var.boot_image_sha256
  }

  provisioner "local-exec" {
    interpreter = [local.tool]
    command     = "ensure-image-vm"
    environment = {
      XO_VM_BOOT_SHA256       = var.boot_image_sha256
      XO_VM_BOOT_VDI          = data.external.boot_image.result.boot_disk_id
      XO_VM_SR                = var.storage_repository_id
      XO_VM_NETWORK           = var.network_id
      XO_VM_TEMPLATE          = var.template_id
      XO_VM_RESOURCE_SET      = var.resource_set_id
      XO_VM_STATE_LABEL       = var.state_label
      XO_VM_STATE_MARKER      = var.state_marker
      XO_VM_STATE_MARKER_FILE = var.state_marker_file
      XO_VM_EAB_PATH          = var.acme_eab_path
    }
    quiet = true
  }
}
