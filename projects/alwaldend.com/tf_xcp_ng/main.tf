terraform {
  required_providers {
    xenorchestra = {
      source  = "vatesfr/xenorchestra"
      version = "0.41.0"
    }
  }
}

data "xenorchestra_template" "bios" {
  name_label = "Generic Linux BIOS"
}

data "xenorchestra_network" "site" {
  name_label = "Pool-wide network 1"
}

data "xenorchestra_sr" "site" {
  name_label = "src_projects_alwaldend_com_vm_disks"
}

data "xenorchestra_resource_set" "site" {
  name = "src_projects_alwaldend_com"
}

# XO's pinned native provider cannot import VHDs or attach standalone VDIs as VM disks.
resource "terraform_data" "website" {
  provisioner "local-exec" {
    interpreter = [abspath("${path.module}/../../../tools/xo_config/cmd/xo_config/xo_config_/xo_config")]
    command     = "ensure-state-vm"
    environment = {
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
