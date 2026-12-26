resource "truenas_app" "managed" {
  for_each = toset(["nextcloud"])

  name        = each.key
  catalog_app = "nextcloud"
  train       = "stable"
  version     = "2.3.60"
  running     = true
  custom_app  = false

  # app.update replaces the network section. Keep its existing TLS certificate
  # and proxy settings while leaving all other sections on the appliance.
  values = jsonencode({
    network = {
      certificate_id = 6
      dns_opts       = []
      networks       = []
      nginx = {
        custom_confs       = []
        proxy_timeout      = 60
        use_different_port = false
      }
      web_port = {
        bind_mode   = "published"
        host_ips    = [local.nextcloud_ip]
        port_number = 443
      }
    }
  })

  lifecycle {
    prevent_destroy = true
  }

  depends_on = [truenas_dataset.managed, truenas_network_interface.lan]
}
