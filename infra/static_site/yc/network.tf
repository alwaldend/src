resource "yandex_vpc_address" "site" {
  name = local.name

  external_ipv4_address {
    zone_id = local.zone
  }

  lifecycle { prevent_destroy = true }
}

data "yandex_dns_zone" "origin" {
  name      = "${local.name}-origin"
  folder_id = var.folder_id

  lifecycle {
    postcondition {
      condition     = self.public
      error_message = "The site needs a public origin zone."
    }
  }
}

resource "yandex_dns_recordset" "origin" {
  zone_id = data.yandex_dns_zone.origin.id
  name    = data.yandex_dns_zone.origin.zone
  type    = "A"
  ttl     = 300
  data    = [one(yandex_vpc_address.site.external_ipv4_address).address]
}

resource "yandex_vpc_network" "site" {
  name = local.name
}

resource "yandex_vpc_subnet" "site" {
  name           = local.name
  network_id     = yandex_vpc_network.site.id
  zone           = local.zone
  v4_cidr_blocks = ["10.18.0.0/24"]
}

resource "yandex_vpc_security_group" "site" {
  name       = local.name
  network_id = yandex_vpc_network.site.id

  dynamic "ingress" {
    for_each = toset([80, 443])
    content {
      protocol       = "TCP"
      port           = ingress.value
      v4_cidr_blocks = ["0.0.0.0/0"]
    }
  }

  egress {
    protocol       = "ANY"
    v4_cidr_blocks = ["0.0.0.0/0"]
  }
}
