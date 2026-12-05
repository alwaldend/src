terraform {
  required_providers {
    routeros = {
      source  = "terraform-routeros/routeros"
      version = "1.99.1"
    }
  }
}

provider "routeros" {}

resource "routeros_system_ntp_client" "router1" {
  enabled = true
  mode    = "unicast"
  servers = ["time.cloudflare.com", "ntp1.vniiftri.ru", "ntp.ix.ru"]
}

resource "routeros_system_ntp_server" "router1" {
  enabled         = true
  use_local_clock = false
}
