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
  name_label = var.xcpng.template
}

data "xenorchestra_sr" "guest" {
  name_label = var.xcpng.storage_repository
}

data "xenorchestra_network" "guest" {
  name_label = var.xcpng.network
}

data "xenorchestra_resource_set" "guest" {
  name = var.xcpng.resource_set
}

locals {
  # Data disk sizes are distinct within each VM. Talos excludes the system disk.
  volume_gib = { EPHEMERAL = 32, LOG = 16, ETCD = 20, CRI = 64 }
  hostnames  = { for name, node in var.nodes : name => coalesce(node.hostname, name) }
  nodes = {
    for name, node in var.nodes : name => merge(node, {
      hostname       = local.hostnames[name]
      memory_min_mib = coalesce(node.memory_min_gib, node.memory_gib) * 1024
      memory_max_mib = node.memory_gib * 1024
      volumes        = ["EPHEMERAL", "LOG", node.machine_type == "controlplane" ? "ETCD" : "CRI"]
      mac = join(":", concat(["02"], [
        for octet in range(5) : substr(sha256(jsonencode([var.cluster_name, local.hostnames[name]])), octet * 2, 2)
      ]))
    })
  }
  nameservers = coalesce(var.network.nameservers, [var.network.gateway])
  network_config = {
    for name, node in local.nodes : name => yamlencode({
      version = 1
      config = [{
        type        = "physical"
        name        = "eth0"
        mac_address = node.mac
        subnets = [{
          type    = "static"
          address = "${node.address}/${var.network.prefix_length}"
          gateway = var.network.gateway
        }]
      }]
    })
  }
  control_planes = [for node in local.nodes : node.address if node.machine_type == "controlplane"]
}

resource "talos_machine_secrets" "this" {
  talos_version = var.talos_version
}

data "talos_machine_configuration" "node" {
  for_each = local.nodes

  cluster_name       = var.cluster_name
  cluster_endpoint   = var.cluster_endpoint
  machine_type       = each.value.machine_type
  machine_secrets    = talos_machine_secrets.this.machine_secrets
  talos_version      = var.talos_version
  kubernetes_version = var.kubernetes_version

  config_patches = concat(
    [
      file("${path.module}/config/reset-install.yaml"),
      file("${path.module}/config/machine.yaml"),
      yamlencode({
        apiVersion = "v1alpha1"
        kind       = "HostnameConfig"
        hostname   = each.value.hostname
        auto       = "off"
      }),
    ],
    [for volume in each.value.volumes : yamlencode({
      apiVersion = "v1alpha1"
      kind       = "VolumeConfig"
      name       = volume
      provisioning = {
        diskSelector = {
          match = "!system_disk && !disk.readonly && !disk.cdrom && disk.size == ${local.volume_gib[volume]}u * GiB"
        }
        minSize = "2GiB"
        grow    = true
      }
    })],
    var.single_node ? [file("${path.module}/config/single-node.yaml")] : [],
    length(local.nameservers) == 0 ? [] : [yamlencode({
      apiVersion  = "v1alpha1"
      kind        = "ResolverConfig"
      nameservers = [for address in local.nameservers : { address = address }]
    })],
    var.trust_forgejo_registry ? [yamlencode({
      apiVersion = "v1alpha1"
      kind       = "RegistryTLSConfig"
      name       = "forgejo.alwaldend.com"
      ca         = file("${path.module}/../../../data/ssl/alwaldend.com/pki_ca_servers.crt")
    })] : [],
    each.value.machine_type == "controlplane" ? local.api_patches : [],
    var.patches.common,
    var.patches[each.value.machine_type],
    each.value.patches,
  )
}

module "node" {
  source   = "../xenorchestra_vm/seeded"
  for_each = local.nodes

  name_label       = each.value.hostname
  name_description = "${var.cluster_name} Talos ${each.value.machine_type}"
  template         = data.xenorchestra_template.guest.id
  resource_set     = data.xenorchestra_resource_set.guest.id
  cpus             = each.value.cpus
  memory_min_mib   = each.value.memory_min_mib
  memory_max_mib   = each.value.memory_max_mib
  tags             = [var.cluster_name, var.xcpng.resource_set]

  cloud_config         = data.talos_machine_configuration.node[each.key].machine_configuration
  cloud_network_config = local.network_config[each.key]
  network_id           = data.xenorchestra_network.guest.id
  mac_address          = each.value.mac
  expected_ip_cidr     = "${each.value.address}/32"

  sr_id = data.xenorchestra_sr.guest.id
  data_disks = [for volume in each.value.volumes : {
    name_label = "${each.value.hostname} ${volume}"
    size_gib   = local.volume_gib[volume]
  }]
}

resource "talos_cluster" "this" {
  node                    = var.nodes[var.bootstrap_node].address
  control_plane_nodes     = local.control_planes
  client_configuration_wo = talos_machine_secrets.this.client_configuration
  kubernetes_version      = data.talos_machine_configuration.node[var.bootstrap_node].kubernetes_version

  depends_on = [module.node]
}

resource "talos_machine_configuration_apply" "node" {
  for_each                       = local.nodes
  node                           = each.value.address
  client_configuration_wo        = talos_machine_secrets.this.client_configuration
  machine_configuration_input_wo = data.talos_machine_configuration.node[each.key].machine_configuration
  apply_mode                     = "no_reboot"

  depends_on = [talos_cluster.this]
}
