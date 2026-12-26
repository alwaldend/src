mock_provider "routeros" {
  mock_data "routeros_ip_firewall" {
    defaults = { rules = { id = "*42" } }
  }
}
mock_provider "yandex" {}

override_module {
  target = module.yc
  outputs = {
    vpc = {}
  }
}

variables {
  folder_id         = "test"
  image_signed_url  = "https://example.invalid"
  wg_public_keys    = {}
  wg_private_keys   = {}
  wg_preshared_keys = {}
}

run "route_pods" {
  command = plan
  assert {
    condition = { for name, route in routeros_ip_route.flux_pods : route.dst_address => route.gateway } == {
      "10.244.0.0/24" = "192.168.10.60"
      "10.244.1.0/24" = "192.168.10.61"
    }
    error_message = "Route each observed pod subnet through its own node."
  }
  assert {
    condition = length(routeros_ip_firewall_filter.flux_guard) == 2 && alltrue([
      for name, guard in routeros_ip_firewall_filter.flux_guard :
      guard.dst_address == routeros_ip_route.flux_pods[name].dst_address && guard.chain == "forward" &&
      guard.action == "jump" && guard.jump_target == routeros_ip_firewall_filter.flux_drop.chain && guard.place_before == "*42"
    ])
    error_message = "Guard both pod ranges before general LAN access."
  }
  assert {
    condition = routeros_ip_firewall_filter.flux_drop.action == "drop" && alltrue([
      for rule in routeros_ip_firewall_filter.flux_web :
      rule.chain == routeros_ip_firewall_filter.flux_drop.chain && rule.protocol == "tcp" && rule.dst_port == "9080" && rule.action == "accept"
      ]) && { for rule in routeros_ip_firewall_filter.flux_web : rule.in_interface => rule.src_address } == {
      "ingress-vpc" = "10.10.0.1"
    }
    error_message = "Allow only the public WireGuard peer's web traffic above the default deny."
  }
}

run "missing_anchor" {
  command = plan
  override_data {
    target = data.routeros_ip_firewall.lan
    values = { rules = { id = "" } }
  }
  expect_failures = [routeros_ip_firewall_filter.flux_guard]
}
