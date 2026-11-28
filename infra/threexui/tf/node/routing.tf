resource "threexui_xray_routing" "config" {
  depends_on = [
    threexui_xray_balancers.config,
    threexui_xray_observatory.observatory,
  ]
  domain_strategy = "AsIs"
  domain_matcher  = "hybrid"

  rule {
    domain       = ["geosite:category-ads"]
    outbound_tag = "blocked"
  }

  rule {
    ip           = ["geoip:private"]
    outbound_tag = "blocked"
  }

  rule {
    inbound_tag  = [threexui_inbound.freedom.tag]
    outbound_tag = "direct"
  }

  dynamic "rule" {
    for_each = threexui_inbound.mullvad_min
    content {
      inbound_tag  = [rule.value.tag]
      outbound_tag = "out-mullvad-min-${rule.key}"
    }
  }

  dynamic "rule" {
    for_each = threexui_inbound.http_proxy
    content {
      inbound_tag  = [rule.value.tag]
      outbound_tag = "out-mullvad-min-${rule.key}"
    }
  }

  rule {
    inbound_tag = concat(
      [threexui_inbound.mullvad_min_lb.tag],
      threexui_inbound.balanced_http_proxy[*].tag,
    )
    balancer_tag = "out-mullvad-min-lb"
  }

  # rule {
  #   port = 53
  #   balancer_tag = "out-mullvad-min-lb"
  # }
}
