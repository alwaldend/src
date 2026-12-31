variable "enabled" {
  description = "Rent one preemptible build VM. Applying false removes it and its boot disk."
  type        = bool
  default     = false
  nullable    = false
}

variable "ssh_ipv4" {
  description = "Operator's public IPv4 address without a CIDR suffix, required when enabled."
  type        = string
  default     = ""
  nullable    = false
  validation {
    condition     = !var.enabled || can(cidrnetmask("${var.ssh_ipv4}/32"))
    error_message = "Set ssh_ipv4 to a single IPv4 address when enabling the builder."
  }
}

variable "zone" {
  description = "Yandex Cloud zone with sufficient AMD Zen 4 capacity and quota."
  type        = string
  default     = "ru-central1-d"
}

variable "size" {
  description = "Supported AMD Zen 4 CPU and memory combination and network SSD capacity."
  type = object({
    cores      = number
    memory_gib = number
    disk_gib   = number
  })
  default  = { cores = 96, memory_gib = 192, disk_gib = 900 }
  nullable = false
}

locals {
  builders = var.enabled ? 1 : 0
  name     = "dev-android-builder"
}

resource "yandex_vpc_network" "builder" {
  count = local.builders
  name  = local.name
}

resource "yandex_vpc_subnet" "builder" {
  count          = local.builders
  name           = local.name
  zone           = var.zone
  network_id     = yandex_vpc_network.builder[count.index].id
  v4_cidr_blocks = ["10.41.0.0/24"]
}

resource "yandex_vpc_security_group" "builder" {
  count      = local.builders
  name       = local.name
  network_id = yandex_vpc_network.builder[count.index].id

  ingress {
    protocol       = "TCP"
    port           = 22
    v4_cidr_blocks = ["${var.ssh_ipv4}/32"]
  }

  egress {
    protocol       = "ANY"
    v4_cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "yandex_compute_instance" "builder" {
  count       = local.builders
  name        = local.name
  zone        = var.zone
  platform_id = "standard-v4a"

  scheduling_policy {
    preemptible = true
  }

  resources {
    cores         = var.size.cores
    core_fraction = 100
    memory        = var.size.memory_gib
  }

  boot_disk {
    auto_delete = true
    initialize_params {
      image_id = "fd8iku26nnkveh8s4di1" # Fedora 43, shared with infra/download/yandex.
      type     = "network-ssd"
      size     = var.size.disk_gib
    }
  }

  network_interface {
    subnet_id          = yandex_vpc_subnet.builder[count.index].id
    security_group_ids = [yandex_vpc_security_group.builder[count.index].id]
    nat                = true
  }

  metadata = {
    user-data = file("${path.module}/../../cloud_init/assets/cloud_init.yaml")
  }
}

output "address" {
  description = "Dynamic SSH address while the build VM is running."
  value       = one(yandex_compute_instance.builder[*].network_interface[0].nat_ip_address)
}
