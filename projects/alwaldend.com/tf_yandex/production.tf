locals {
  production_ip = "10.40.0.19"
}

resource "yandex_vpc_network" "production" { name = "website-production" }
resource "yandex_vpc_subnet" "production" {
  name           = "website-production"
  network_id     = yandex_vpc_network.production.id
  zone           = local.zone
  v4_cidr_blocks = [cidrsubnet("${local.production_ip}/24", 0, 0)]
}

resource "yandex_vpc_security_group" "production" {
  name       = "website-production"
  network_id = yandex_vpc_network.production.id
  ingress {
    protocol       = "TCP"
    port           = 80
    v4_cidr_blocks = ["0.0.0.0/0"]
  }
  ingress {
    protocol       = "TCP"
    port           = 443
    v4_cidr_blocks = ["0.0.0.0/0"]
  }
  egress {
    protocol       = "ANY"
    v4_cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "yandex_compute_disk" "production_state" {
  name     = "website-production-acme"
  zone     = local.zone
  type     = "network-hdd"
  size     = 1
  image_id = local.acme_seed_image
  lifecycle { prevent_destroy = true }
}

resource "yandex_compute_instance" "production" {
  name        = "website-production"
  zone        = local.zone
  platform_id = "standard-v3"
  resources {
    cores         = 2
    core_fraction = 50
    memory        = 2
  }
  boot_disk {
    auto_delete = true
    initialize_params {
      image_id = "fd8qiel7oom473dfsq7s"
      size     = 1
      type     = "network-hdd"
    }
  }
  secondary_disk {
    disk_id     = yandex_compute_disk.production_state.id
    device_name = "site-acme"
    auto_delete = false
  }
  network_interface {
    subnet_id          = yandex_vpc_subnet.production.id
    ip_address         = local.production_ip
    nat                = true
    security_group_ids = [yandex_vpc_security_group.production.id]
  }
}

resource "yandex_dns_zone" "production" {
  name   = "website-production"
  zone   = "${local.records.website_production_ns1.NS.name}.alwaldend.com."
  public = true
}

resource "yandex_dns_recordset" "production" {
  zone_id = yandex_dns_zone.production.id
  name    = "host1.${yandex_dns_zone.production.zone}"
  type    = "A"
  ttl     = 60
  data    = [yandex_compute_instance.production.network_interface[0].nat_ip_address]
}

output "production_address" { value = yandex_compute_instance.production.network_interface[0].nat_ip_address }
