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

module "website" {
  source = "../../tf_modules/xenorchestra_image_vm"

  boot_image_sha256     = local.boot_image_sha256
  storage_repository_id = data.xenorchestra_sr.site.id
  network_id            = data.xenorchestra_network.site.id
  template_id           = data.xenorchestra_template.bios.id
  resource_set_id       = data.xenorchestra_resource_set.site.id
  state_label           = "site-acme"
  state_marker          = "alwaldend.com ACME state\n"
  state_marker_file     = "website-acme-volume"
  acme_eab_path         = "pki/ica_servers/roles/src_projects_alwaldend_com_nanos_pki_server/acme/new-eab"
}
