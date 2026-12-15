terraform {
  required_providers {
    yandex = {
      source = "yandex-cloud/yandex"
    }
  }
}

provider "yandex" {
  folder_id = var.folder_id
}

variable "folder_id" {
  type        = string
  description = "Static site folder supplied by AL."
}

variable "image_id" {
  type        = string
  default     = null
  description = "Immutable static site image ID, required when planning the instance group."
}

locals {
  name = "static-site"
  zone = "ru-central1-a"
}

output "buckets" {
  value = {
    content = yandex_storage_bucket.content.bucket
    state   = yandex_storage_bucket.state.bucket
    config  = yandex_storage_bucket.config.bucket
  }
}
