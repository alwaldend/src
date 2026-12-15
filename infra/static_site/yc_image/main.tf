terraform {
  required_providers {
    yandex = {
      source = "yandex-cloud/yandex"
    }
  }
}

provider "yandex" {}

variable "folder_id" {
  type        = string
  description = "Static site folder supplied by AL."
}

variable "bucket_name" {
  type        = string
  description = "Transfer bucket shared with the image publisher."
}

resource "yandex_kms_symmetric_key" "images" {
  name              = "static-site-images"
  folder_id         = var.folder_id
  default_algorithm = "AES_128"
  rotation_period   = "8760h"
}

resource "yandex_storage_bucket" "staging" {
  folder_id     = var.folder_id
  bucket        = var.bucket_name
  force_destroy = false
  max_size      = 10 * 1024 * 1024 * 1024

  anonymous_access_flags {
    read        = false
    list        = false
    config_read = false
  }

  server_side_encryption_configuration {
    rule {
      apply_server_side_encryption_by_default {
        sse_algorithm     = "aws:kms"
        kms_master_key_id = yandex_kms_symmetric_key.images.id
      }
    }
  }

  lifecycle_rule {
    enabled                                = true
    abort_incomplete_multipart_upload_days = 1
    expiration {
      days = 1
    }
  }
}
