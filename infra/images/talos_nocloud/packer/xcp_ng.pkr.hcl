packer {
  required_plugins {
    xenserver = {
      source  = "github.com/vatesfr/xenserver"
      version = "= 0.12.0"
    }
  }
}

variable "remote_host" {
  type = string
}

variable "remote_username" {
  type    = string
  default = env("XCPNG_USERNAME")
}

variable "remote_password" {
  type      = string
  sensitive = true
  default   = env("XCPNG_PASSWORD")
}

variable "iso_url" {
  type = string
}

variable "iso_checksum" {
  type = string

  validation {
    condition     = can(regex("^sha256:[0-9a-fA-F]{64}$", var.iso_checksum))
    error_message = "The installer ISO requires a SHA-256 checksum in sha256:HEX form."
  }
}

variable "iso_sr" {
  type = string
}

variable "vm_sr" {
  type = string
}

variable "network" {
  type = string
}

variable "template_name" {
  type = string
}

variable "install_address" {
  type = string

  validation {
    condition     = can(regex("^[0-9.]+$", var.install_address)) && can(cidrhost("${var.install_address}/32", 0))
    error_message = "The installation address must be an IPv4 address."
  }
}

variable "network_config_file" {
  type    = string
  default = ""

  validation {
    condition     = var.network_config_file == "" || basename(var.network_config_file) == "network-config"
    error_message = "The NoCloud network configuration file must be named network-config."
  }
}

source "xenserver-iso" "talos_nocloud" {
  remote_host     = var.remote_host
  remote_username = var.remote_username
  remote_password = var.remote_password
  iso_url         = var.iso_url
  iso_checksum    = var.iso_checksum
  sr_iso_name     = var.iso_sr
  sr_name         = var.vm_sr
  network_names   = [var.network]
  vm_name         = var.template_name
  firmware        = "bios"
  vcpus_max       = 2
  vcpus_atstartup = 2
  vm_memory       = 4096
  disk_size       = 20480
  install_timeout = "30m"
  keep_vm         = "on_success"
  format          = "none"

  cd_files = concat(
    ["seed/meta-data", "seed/user-data"],
    var.network_config_file == "" ? [] : [var.network_config_file],
  )
  communicator = "none"
  # The pinned Vates plugin validates this field even with the communicator disabled.
  ssh_username = "talos"
  ip_getter    = "tools"
}

build {
  sources = ["source.xenserver-iso.talos_nocloud"]

  provisioner "shell-local" {
    environment_vars = ["TALOS_INSTALL_ADDRESS=${var.install_address}"]
    execute_command  = ["/bin/sh", "-c", "{{.Vars}} /bin/sh '{{.Script}}'"]
    script           = "wait_for_install.sh"
  }
}
