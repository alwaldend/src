terraform {
  required_providers {
    talos = {
      source  = "siderolabs/talos"
      version = "0.12.0"
    }
    vault = {
      source  = "hashicorp/vault"
      version = "5.8.0"
    }
    xenorchestra = {
      source  = "vatesfr/xenorchestra"
      version = "0.41.0"
    }
  }
}

data "xenorchestra_template" "guest" {
  name_label = "talos-v1.14.7-nocloud.templates.xcp-ng.alwaldend.com"
}

data "xenorchestra_sr" "guest" {
  name_label = "Local storage"
}

data "xenorchestra_network" "guest" {
  name_label = "Pool-wide network 1"
}

data "xenorchestra_resource_set" "guest" {
  name = "src_infra_flux"
}

variable "oidc_client_id" {
  description = "Vault OIDC audience for Kubernetes deployment."
  type        = string
}

variable "oidc_issuer" {
  description = "Vault OIDC issuer for Kubernetes deployment."
  type        = string
}

locals {
  cluster_name        = "flux"
  talos_version       = "v1.14"
  record              = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records.host1.A
  hostname            = "${local.record.name}.alwaldend.com"
  kubernetes_endpoint = "https://${local.hostname}:6443"
  mac = join(":", concat(["02"], [
    for octet in range(5) : substr(sha256(local.hostname), octet * 2, 2)
  ]))
}

resource "talos_machine_secrets" "flux" {
  talos_version = local.talos_version
}

data "talos_machine_configuration" "flux" {
  cluster_name       = local.cluster_name
  cluster_endpoint   = local.kubernetes_endpoint
  machine_type       = "controlplane"
  machine_secrets    = talos_machine_secrets.flux.machine_secrets
  talos_version      = local.talos_version
  kubernetes_version = "1.37.1"

  config_patches = split("\n---\n", templatefile("${path.module}/controlplane.yaml.tftpl", {
    hostname        = local.hostname
    oidc_issuer     = var.oidc_issuer
    oidc_client_id  = var.oidc_client_id
    oidc_ca         = trimspace(file("${path.module}/../../../data/ssl/alwaldend.com/pki_ca_servers.crt"))
    dev_address     = jsondecode(file("${path.module}/../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address
    vault_address   = jsondecode(file("${path.module}/../../vault/dns/dnsconfig.json")).records.host1.A.address
    metrics_address = jsondecode(file("${path.module}/../../victoria_metrics/dns/dnsconfig.json")).records.local.A.address
  }))
}

data "talos_client_configuration" "flux" {
  cluster_name         = local.cluster_name
  client_configuration = talos_machine_secrets.flux.client_configuration
  endpoints            = [local.hostname]
  nodes                = [local.hostname]
}

resource "xenorchestra_vm" "flux" {
  name_label       = local.hostname
  name_description = "Flux Talos control-plane guest managed by infra/flux"
  template         = data.xenorchestra_template.guest.id
  resource_set     = data.xenorchestra_resource_set.guest.id
  cpus             = 2
  memory_max       = 4 * 1024 * 1024 * 1024
  memory_min       = 4 * 1024 * 1024 * 1024
  auto_poweron     = true
  power_state      = "Running"
  tags             = ["flux", "src_infra_flux"]

  cloud_config = data.talos_machine_configuration.flux.machine_configuration

  cloud_network_config = templatefile("${path.module}/network.yaml.tftpl", {
    address = local.record.address
    mac     = local.mac
  })

  network {
    network_id       = data.xenorchestra_network.guest.id
    mac_address      = local.mac
    expected_ip_cidr = "${local.record.address}/32"
  }

  disk {
    sr_id      = data.xenorchestra_sr.guest.id
    name_label = "${local.hostname} boot"
    size       = 20 * 1024 * 1024 * 1024
  }

  timeouts {
    create = "20m"
  }
}

resource "talos_cluster" "flux" {
  node                    = local.record.address
  endpoint                = local.hostname
  client_configuration_wo = talos_machine_secrets.flux.client_configuration
  kubernetes_version      = data.talos_machine_configuration.flux.kubernetes_version

  lifecycle {
    replace_triggered_by = [xenorchestra_vm.flux.id]
  }
}
