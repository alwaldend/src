terraform {
  required_providers {
    yandex = {
      source  = "yandex-cloud/yandex"
      version = "0.203.0"
    }
  }
}

provider "yandex" { folder_id = var.folder_id }

variable "folder_id" { type = string }
