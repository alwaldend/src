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
  name_label = "talos-v1.14.8-nocloud.templates.xcp-ng.alwaldend.com"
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
  cluster             = jsondecode(file("${path.module}/../cluster.json"))
  talos_version       = "v1.14"
  records             = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
  talos_data_disk_gib = 24
  node_data_disk_gib  = 32
  machine_types       = local.cluster.machineTypes
  hostnames           = { for host in keys(local.machine_types) : host => "${local.records[host].A.name}.alwaldend.com" }
  nodes = {
    for host, machine_type in local.machine_types : host => {
      machine_type = machine_type
      hostname     = local.hostnames[host]
      address      = local.records[host].A.address
      mac = join(":", concat(["02"], [
        for octet in range(5) : substr(sha256(local.hostnames[host]), octet * 2, 2)
      ]))
    }
  }
  server_ca = trimspace(file("${path.module}/../../../data/ssl/alwaldend.com/pki_ca_servers.crt"))
}

resource "talos_machine_secrets" "flux" {
  talos_version = local.talos_version
}

data "talos_machine_configuration" "flux" {
  for_each = local.nodes

  cluster_name       = local.cluster.name
  cluster_endpoint   = local.cluster.kubernetesEndpoint
  machine_type       = each.value.machine_type
  machine_secrets    = talos_machine_secrets.flux.machine_secrets
  talos_version      = local.talos_version
  kubernetes_version = "1.37.1"

  config_patches = concat(
    split("\n---\n", templatefile("${path.module}/machine.yaml.tftpl", {
      hostname            = each.value.hostname
      is_control_plane    = each.value.machine_type == "controlplane"
      talos_data_disk_gib = local.talos_data_disk_gib
      node_data_disk_gib  = local.node_data_disk_gib
    })),
    each.value.machine_type == "controlplane" ? split("\n---\n", templatefile("${path.module}/controlplane.yaml.tftpl", {
      oidc_issuer     = var.oidc_issuer
      oidc_client_id  = var.oidc_client_id
      oidc_ca         = local.server_ca
      dev_address     = jsondecode(file("${path.module}/../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address
      vault_address   = jsondecode(file("${path.module}/../../vault/dns/dnsconfig.json")).records.host1.A.address
      metrics_address = jsondecode(file("${path.module}/../../victoria_metrics/dns/dnsconfig.json")).records.local.A.address
      lan_address     = jsondecode(file("${path.module}/../../ingress/dns/dnsconfig.json")).records.host1_dc1.A.address
      wg_address      = split("/", yamldecode(file("${path.module}/../../ingress/ansible/inventory.yaml")).ingress.hosts["host1.ingress.alwaldend.com"].wg_ip)[0]
      worker_address  = local.nodes.worker1.address
    })) : [],
    [templatefile("${path.module}/registry.yaml.tftpl", {
      server_ca = local.server_ca
    })],
  )
}

resource "xenorchestra_vm" "flux" {
  for_each = local.nodes

  name_label       = each.value.hostname
  name_description = "Flux Talos ${each.value.machine_type} guest managed by infra/flux"
  template         = data.xenorchestra_template.guest.id
  resource_set     = data.xenorchestra_resource_set.guest.id
  cpus             = 2
  memory_max       = 4 * 1024 * 1024 * 1024
  memory_min       = 4 * 1024 * 1024 * 1024
  auto_poweron     = true
  power_state      = "Running"
  tags             = ["flux", "src_infra_flux"]

  cloud_config = data.talos_machine_configuration.flux[each.key].machine_configuration

  cloud_network_config = templatefile("${path.module}/network.yaml.tftpl", {
    address = each.value.address
    mac     = each.value.mac
  })

  network {
    network_id       = data.xenorchestra_network.guest.id
    mac_address      = each.value.mac
    expected_ip_cidr = "${each.value.address}/32"
  }

  disk {
    sr_id      = data.xenorchestra_sr.guest.id
    name_label = "${each.value.hostname} boot"
    size       = 20 * 1024 * 1024 * 1024
  }

  disk {
    sr_id      = data.xenorchestra_sr.guest.id
    name_label = "${each.value.hostname} Talos data"
    size       = local.talos_data_disk_gib * 1024 * 1024 * 1024
  }

  disk {
    sr_id      = data.xenorchestra_sr.guest.id
    name_label = "${each.value.hostname} Kubernetes node data"
    size       = local.node_data_disk_gib * 1024 * 1024 * 1024
  }

  # Template and NoCloud data seed new disks. Never replace a VM to refresh them.
  lifecycle {
    ignore_changes = [template, cloud_config]
  }

  timeouts {
    create = "20m"
  }
}

resource "talos_cluster" "flux" {
  node                    = local.nodes.controlplane1.address
  endpoint                = local.nodes.controlplane1.hostname
  client_configuration_wo = talos_machine_secrets.flux.client_configuration
  kubernetes_version      = data.talos_machine_configuration.flux["controlplane1"].kubernetes_version

  lifecycle {
    replace_triggered_by = [xenorchestra_vm.flux["controlplane1"].id]
  }
}

# NoCloud seeds new VMs only. Reject changes that require a reboot.
resource "talos_machine_configuration_apply" "controlplane" {
  node                           = local.nodes.controlplane1.address
  endpoint                       = local.nodes.controlplane1.hostname
  client_configuration_wo        = talos_machine_secrets.flux.client_configuration
  machine_configuration_input_wo = data.talos_machine_configuration.flux["controlplane1"].machine_configuration
  apply_mode                     = "no_reboot"

  depends_on = [talos_cluster.flux]
}
