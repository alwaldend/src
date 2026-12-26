locals {
  records      = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
  management   = local.records.host1.A.address
  nextcloud_ip = local.records.cloud_dc1.A.address
  router       = "192.168.1.1"
}

# Pin the current DHCP-supplied gateway and resolver before switching to static IPs.
resource "truenas_network_config" "lan" {
  ipv4gateway = local.router
  nameserver1 = local.router
}

# Release the wildcard listener before the Nextcloud address becomes reachable.
resource "truenas_system_general" "management" {
  ui_address = [local.management]

  depends_on = [truenas_network_config.lan]
}

resource "truenas_network_interface" "lan" {
  name      = "enp3s0"
  type      = "PHYSICAL"
  ipv4_dhcp = false
  ipv6_auto = true

  aliases = [
    { type = "INET", address = local.management, netmask = 24 },
    { type = "INET", address = local.nextcloud_ip, netmask = 32 },
  ]

  lifecycle {
    prevent_destroy = true
    precondition {
      condition     = local.management != local.nextcloud_ip
      error_message = "Nextcloud needs its own IP, separate from the TrueNAS UI."
    }
  }

  depends_on = [truenas_system_general.management]
}
