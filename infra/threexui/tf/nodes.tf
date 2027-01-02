locals {
  nodes = {
    yc1 = {
      address = "yc1.nodes.threexui.alwaldend.com"
      mullvad_min = [
        "us-sjc-wg-001",
        "dk-cph-wg-102",
        "ca-mtr-wg-301",
        "jp-osa-wg-102",
        "nz-akl-wg-302",
      ]
    }
  }
}

provider "threexui" {
  alias    = "yc1"
  endpoint = "https://${local.nodes.yc1.address}${var.node_xui_base_path}"
  username = var.node_xui_username
  password = var.node_xui_password
}

module "node_yc1" {
  source = "./node"
  providers = {
    threexui = threexui.yc1
  }
  xui_base_path = var.node_xui_base_path
  xui_address   = local.nodes.yc1.address
  xui_url       = "https://${local.nodes.yc1.address}${var.node_xui_base_path}"
  xui_username  = var.node_xui_username
  xui_password  = var.node_xui_password
  mullvad_key   = var.mullvad_keys["yc1"]
  mullvad_min   = local.nodes.yc1.mullvad_min
  http_proxies  = var.http_proxies
  balanced_http_proxy = {
    port = 40250
    user = "t3code"
  }
}

resource "threexui_node" "nodes" {
  for_each        = local.nodes
  name            = each.key
  remark          = each.value.address
  scheme          = "https"
  address         = each.value.address
  port            = 443
  base_path       = "${var.node_xui_base_path}/"
  api_token       = var.node_xui_tokens[each.key]
  enable          = true
  outbound_tag    = ""
  tls_verify_mode = "mtls"
}
