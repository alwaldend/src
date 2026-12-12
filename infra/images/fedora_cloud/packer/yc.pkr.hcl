packer {
  required_plugins {
    yandex = {
      source  = "github.com/hashicorp/yandex"
      version = "= 1.1.3"
    }
  }
}

variable "bucket_name" {
  type    = string
  default = env("TF_VAR_bucket_name")

  validation {
    condition     = length(var.bucket_name) > 0
    error_message = "The publishing bucket name is required."
  }
}

variable "folder_id" {
  type    = string
  default = env("YC_FOLDER_ID")
}

variable "service_account_id" {
  type    = string
  default = env("TF_VAR_service_account_id")
}

variable "disk_path" {
  type = string
}

source "null" "fedora_cloud" {
  communicator = "none"
}

build {
  sources = ["source.null.fedora_cloud"]

  post-processors {
    post-processor "artifice" {
      files = ["fedora-cloud.qcow2"]
    }

    post-processor "yandex-import" {
      folder_id          = var.folder_id
      service_account_id = var.service_account_id
      bucket             = var.bucket_name
      object_name        = "images/${basename(var.disk_path)}"
      skip_clean         = true
      image_name         = "fedora-cloud-${formatdate("YYYYMMDDhhmmss", timestamp())}"
      image_family       = "fedora-cloud"
    }
  }
}
