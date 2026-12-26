mock_provider "truenas" {}
mock_provider "random" {}
mock_provider "vault" {}

run "direct_https" {
  command = plan
  plan_options {
    target = [truenas_app.managed]
  }

  assert {
    condition = (
      truenas_network_interface.lan.aliases[0].address == "192.168.1.209" &&
      truenas_network_interface.lan.aliases[1].address == local.nextcloud_ip &&
      !truenas_network_interface.lan.ipv4_dhcp &&
      one(truenas_system_general.management.ui_address) == "192.168.1.209" &&
      truenas_network_config.lan.ipv4gateway == "192.168.1.1" &&
      truenas_network_config.lan.nameserver1 == "192.168.1.1"
    )
    error_message = "Preserve the NAS management IP, route and resolver without exposing the UI on the app address."
  }

  assert {
    condition = (
      local.records.cloud_root_dc1.CNAME.target == "${local.records.cloud_dc1.A.name}." &&
      local.records.cloud_root_dc1.dsp == ["dc1"] &&
      local.records.cloud_root_global.CNAME.target == "ingress.alwaldend.com." &&
      local.records.cloud_root_global.dsp == ["global"]
    )
    error_message = "DC1 must use direct HTTPS and only public clients should go through the shared gateway."
  }

  assert {
    condition = try(
      jsondecode(truenas_app.managed["nextcloud"].values).network.web_port.port_number == 443 &&
      jsondecode(truenas_app.managed["nextcloud"].values).network.web_port.bind_mode == "published" &&
      jsondecode(truenas_app.managed["nextcloud"].values).network.web_port.host_ips == ["192.168.1.9"] &&
      jsondecode(truenas_app.managed["nextcloud"].values).network.certificate_id == 6,
      false
    )
    error_message = "Nextcloud must serve verified HTTPS on its dedicated IP only."
  }
}
