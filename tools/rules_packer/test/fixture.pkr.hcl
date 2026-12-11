packer {
  required_plugins {
    yandex = {
      source  = "github.com/hashicorp/yandex"
      version = "= 1.1.3"
    }
    xenserver = {
      source  = "github.com/vatesfr/xenserver"
      version = "= 0.12.0"
    }
  }
}

variable "manifest_path" {
  type    = string
  default = "manifest.json"
}

source "null" "fixture" {
  communicator = "none"
}

build {
  name    = trimspace(file("build_name.txt"))
  sources = ["source.null.fixture"]

  post-processor "manifest" {
    output = var.manifest_path
  }
}
