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

locals {
  records = jsondecode(file("${path.module}/../dnsconfig.json")).records
}

# Instance Groups registers public VM addresses at the origin apex.
resource "yandex_dns_zone" "origin" {
  name   = "static-site-origin"
  zone   = local.records.site.CNAME.target
  public = true
}
