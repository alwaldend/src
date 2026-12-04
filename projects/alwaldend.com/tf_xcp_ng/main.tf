terraform {
  required_providers {
    external = {
      source  = "hashicorp/external"
      version = "2.3.5"
    }
    xenorchestra = {
      source  = "vatesfr/xenorchestra"
      version = "0.41.0"
    }
  }
}

variable "boot_image_sha256" {
  type        = string
  description = "SHA-256 of the published Nanos boot VHD to run"
  default     = "dbb3a9103a3aa3276e5519a1dc766980959000e670cab8f88e888a19a2c0f947"

  validation {
    condition     = can(regex("^[0-9a-f]{64}$", lower(var.boot_image_sha256)))
    error_message = "The boot image SHA-256 must contain exactly 64 hexadecimal digits."
  }
}

variable "website_storage_repository_name" {
  type        = string
  description = "Name of the site's XCP-ng storage repository, shared with the image publisher"
}

locals {
  xo_config         = abspath("${path.module}/../../../tools/xo_config/cmd/xo_config/xo_config_/xo_config")
  boot_image_sha256 = lower(var.boot_image_sha256)
}

data "xenorchestra_template" "bios" {
  name_label = "Generic Linux BIOS"
}

data "xenorchestra_network" "site" {
  name_label = "Pool-wide network 1"
}

data "xenorchestra_sr" "site" {
  name_label = var.website_storage_repository_name
}

data "xenorchestra_resource_set" "site" {
  name = "src_projects_alwaldend_com"
}

data "external" "boot_image" {
  program = [local.xo_config, "find-boot-vhd"]
  query = {
    sr     = data.xenorchestra_sr.site.id
    sha256 = local.boot_image_sha256
  }
}

# The XO provider exposes a VM disk's VDI ID as a read-only field.
resource "terraform_data" "website" {
  triggers_replace = {
    boot_disk_id = data.external.boot_image.result.boot_disk_id
    sha256       = local.boot_image_sha256
  }

  provisioner "local-exec" {
    interpreter = [local.xo_config]
    command     = "ensure-image-vm"
    environment = {
      XO_VM_BOOT_SHA256       = local.boot_image_sha256
      XO_VM_BOOT_VDI          = data.external.boot_image.result.boot_disk_id
      XO_VM_SR                = data.xenorchestra_sr.site.id
      XO_VM_NETWORK           = data.xenorchestra_network.site.id
      XO_VM_TEMPLATE          = data.xenorchestra_template.bios.id
      XO_VM_RESOURCE_SET      = data.xenorchestra_resource_set.site.id
      XO_VM_STATE_LABEL       = "site-acme"
      XO_VM_STATE_MARKER      = "alwaldend.com ACME state\n"
      XO_VM_STATE_MARKER_FILE = "website-acme-volume"
      XO_VM_EAB_PATH          = "pki/ica_servers/roles/src_projects_alwaldend_com_nanos_pki_server/acme/new-eab"
    }
    quiet = true
  }
}
