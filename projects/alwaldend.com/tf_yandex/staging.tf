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
  zone = "ru-central1-a"
  nic  = jsondecode(file("${path.module}/../cmd/server/staging.json")).RunConfig.Nics[0]
}

resource "yandex_vpc_network" "staging" { name = "website-staging" }
resource "yandex_vpc_subnet" "staging" {
  name           = "website-staging"
  network_id     = yandex_vpc_network.staging.id
  zone           = local.zone
  v4_cidr_blocks = [cidrsubnet("${local.nic.IPAddress}/24", 0, 0)]
}

resource "yandex_vpc_security_group" "staging" {
  name       = "website-staging"
  network_id = yandex_vpc_network.staging.id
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

resource "yandex_compute_disk" "staging_state" {
  name     = "website-staging-acme"
  zone     = local.zone
  type     = "network-hdd"
  size     = 1
  image_id = "fd851sdul9ovtj6ch8tq"
  lifecycle { prevent_destroy = true }
}

resource "yandex_compute_instance" "staging" {
  name        = "website-staging"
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
      image_id = "fd8gk5d0quhqoaeml168"
      size     = 1
      type     = "network-hdd"
    }
  }
  secondary_disk {
    disk_id     = yandex_compute_disk.staging_state.id
    device_name = "site-acme"
    auto_delete = false
  }
  network_interface {
    subnet_id          = yandex_vpc_subnet.staging.id
    ip_address         = local.nic.IPAddress
    nat                = true
    security_group_ids = [yandex_vpc_security_group.staging.id]
  }
}

locals {
  records = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
}

resource "yandex_dns_zone" "staging" {
  name   = "website-staging"
  zone   = "${local.records.website_staging_ns1.NS.name}.alwaldend.com."
  public = true
}

resource "yandex_dns_recordset" "staging" {
  zone_id = yandex_dns_zone.staging.id
  name    = local.records.www_staging.CNAME.target
  type    = "A"
  ttl     = 60
  data    = [yandex_compute_instance.staging.network_interface[0].nat_ip_address]
}

output "staging_address" { value = yandex_compute_instance.staging.network_interface[0].nat_ip_address }
