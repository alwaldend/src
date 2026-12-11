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

variable "ssh_public_key_file" {
  type = string
}

variable "ssh_private_key_file" {
  type = string
}

source "xenserver-iso" "fedora_cloud" {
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

  http_directory       = "http"
  ip_getter            = "http"
  ssh_username         = "packer"
  ssh_private_key_file = var.ssh_private_key_file
  ssh_timeout          = "30m"
  boot_wait            = "10s"
  boot_command = [
    "<up>c<wait>",
    "linux /images/pxeboot/vmlinuz inst.stage2=hd:LABEL=Fedora-S-dvd-x86_64-44 ip=dhcp",
    " inst.text inst.ks=http://{{ .HTTPIP }}:{{ .HTTPPort }}/fedora.ks",
    " packer.sshkey=${base64encode(trimspace(file(var.ssh_public_key_file)))}<enter><wait>",
    "initrd /images/pxeboot/initrd.img<enter><wait>",
    "boot<enter>",
  ]
}

build {
  sources = ["source.xenserver-iso.fedora_cloud"]

  provisioner "shell" {
    inline = [
      "sudo cloud-init status --wait",
      "sudo cloud-init clean --logs --seed --machine-id",
      "sudo rm -f /home/packer/.ssh/authorized_keys /etc/ssh/ssh_host_*",
      "sudo rm -f /etc/sudoers.d/packer",
    ]
  }
}
