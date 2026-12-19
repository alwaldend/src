terraform {
  required_providers {
    vault = {
      source = "hashicorp/vault"
    }
    yandex = {
      source = "yandex-cloud/yandex"
    }
  }
}

provider "yandex" {}

provider "vault" {
  skip_child_token = true
}

variable "folder_id" {
  type        = string
  description = "Repository bucket folder selected by AL."
}

resource "yandex_kms_symmetric_key" "repo" {
  name                = "repo-bucket"
  folder_id           = var.folder_id
  default_algorithm   = "AES_256"
  rotation_period     = "8760h"
  deletion_protection = true
}

resource "yandex_storage_bucket" "repo" {
  bucket        = "com-alwaldend-src-infra-repo-bucket"
  folder_id     = var.folder_id
  max_size      = 1000 * 1000 * 1000 * 1000
  force_destroy = false

  anonymous_access_flags {
    read        = false
    list        = false
    config_read = false
  }

  versioning {
    enabled = false
  }

  server_side_encryption_configuration {
    rule {
      apply_server_side_encryption_by_default {
        sse_algorithm     = "aws:kms"
        kms_master_key_id = yandex_kms_symmetric_key.repo.id
      }
    }
  }
}
