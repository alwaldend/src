locals {
  flux_pods  = jsondecode(file("${path.module}/../ansible/files/flux-pods.json"))
  flux_nodes = jsondecode(file("${path.module}/../../flux/dns/dnsconfig.json")).records
  flux_gateways = {
    bridge1     = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records.host1_dc1.A.address
    ingress-vpc = split("/", yamldecode(file("${path.module}/../ansible/inventory.yaml")).ingress.hosts["host1.ingress.alwaldend.com"].wg_ip)[0]
  }
  flux_web_port = "9080"
}

data "routeros_ip_firewall" "lan" {
  rules {
    filter = {
      chain    = "forward"
      action   = "accept"
      comment  = "accept forward LAN"
      disabled = "false"
    }
  }
}

resource "routeros_ip_firewall_filter" "flux_drop" {
  chain   = "ingress-flux-pods"
  action  = "drop"
  comment = "tf[infra/ingress]: deny other pod traffic"
}

resource "routeros_ip_firewall_filter" "flux_web" {
  for_each     = local.flux_gateways
  chain        = routeros_ip_firewall_filter.flux_drop.chain
  action       = "accept"
  in_interface = each.key
  src_address  = each.value
  protocol     = "tcp"
  dst_port     = local.flux_web_port
  comment      = "tf[infra/ingress]: Flux web from ${each.key}"
  place_before = routeros_ip_firewall_filter.flux_drop.id

  lifecycle {
    ignore_changes = [place_before]
  }
}

resource "routeros_ip_firewall_filter" "flux_guard" {
  for_each     = local.flux_pods
  chain        = "forward"
  action       = "jump"
  jump_target  = routeros_ip_firewall_filter.flux_drop.chain
  dst_address  = each.value
  comment      = "tf[infra/ingress]: guard Flux pods on ${each.key}"
  place_before = try(one(data.routeros_ip_firewall.lan.rules[*].id), null)

  lifecycle {
    ignore_changes = [place_before]
    precondition {
      condition     = try(length(one(data.routeros_ip_firewall.lan.rules[*].id)) > 0, false)
      error_message = "Expected exactly one enabled accept forward LAN rule."
    }
  }
}

# The DC1 proxy and the nodes share a subnet. Keep replies on Router1 so
# connection tracking sees both directions even on this same-LAN path.
resource "routeros_ip_firewall_nat" "flux_dc1" {
  for_each      = local.flux_pods
  chain         = "srcnat"
  action        = "masquerade"
  src_address   = local.flux_gateways.bridge1
  dst_address   = each.value
  out_interface = "bridge1"
  protocol      = "tcp"
  dst_port      = local.flux_web_port
  comment       = "tf[infra/ingress]: symmetric DC1 return via ${each.key}"
}

resource "routeros_ip_route" "flux_pods" {
  for_each    = local.flux_pods
  dst_address = each.value
  gateway     = local.flux_nodes[each.key].A.address
  comment     = "tf[infra/ingress]: Flux pods on ${each.key}"

  depends_on = [
    routeros_ip_firewall_filter.flux_guard,
    routeros_ip_firewall_filter.flux_web,
    routeros_ip_firewall_nat.flux_dc1,
  ]
}
