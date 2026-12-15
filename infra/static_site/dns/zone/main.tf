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

variable "publish_address" {
  type        = bool
  default     = false
  description = "Publish the existing static-site address after hosting is provisioned."
}

locals {
  records = jsondecode(file("${path.module}/../dnsconfig.json")).records
}

resource "yandex_dns_zone" "site" {
  name   = "static-site"
  zone   = local.records.yc_ns1.NS.name
  public = true
}

data "yandex_vpc_address" "site" {
  count     = var.publish_address ? 1 : 0
  folder_id = var.folder_id
  name      = "static-site"
}

resource "yandex_dns_recordset" "site" {
  count   = var.publish_address ? 1 : 0
  zone_id = yandex_dns_zone.site.id
  name    = yandex_dns_zone.site.zone
  type    = "A"
  ttl     = 300
  data    = [one(data.yandex_vpc_address.site[count.index].external_ipv4_address).address]
}
