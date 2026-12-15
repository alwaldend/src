terraform {
  required_providers {
    yandex = {
      source  = "yandex-cloud/yandex"
      version = "0.203.0"
    }
  }
  backend "http" {}
}

provider "yandex" { folder_id = var.folder_id }

variable "folder_id" { type = string }

variable "staging_bucket" { type = string }

# Only original images without runtime data are published. Compute imports its own copy.
resource "yandex_storage_bucket" "staging" {
  bucket   = var.staging_bucket
  max_size = 10737418240
  lifecycle_rule {
    enabled = true
    expiration { days = 1 }
  }
}

locals {
  zone            = "ru-central1-a"
  acme_seed_image = "fd851sdul9ovtj6ch8tq"
  records         = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
}
