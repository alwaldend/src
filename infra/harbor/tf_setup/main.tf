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

provider "vault" {
  skip_child_token = true
}

variable "talos_config_path" {
  description = "Harbor AppRole KV path for the Talos client credentials and Kubernetes CA."
  type        = string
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
  records  = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records
  endpoint = "https://${local.records.api.CNAME.name}.alwaldend.com:6443"
  node = {
    machine_type   = "controlplane"
    hostname       = "${local.records.controlplane1.A.name}.alwaldend.com"
    address        = local.records.controlplane1.A.address
    cpus           = 2
    memory_min_gib = 2
    memory_gib     = 4
  }
}

module "cluster" {
  source           = "../../../projects/tf_modules/talos_cluster_xcpng"
  cluster_name     = "harbor"
  cluster_endpoint = local.endpoint
  bootstrap_node   = "controlplane1"
  single_node      = true
  vault            = { path = var.talos_config_path }

  xcpng = {
    template           = "talos-v1.14.8-nocloud.templates.xcp-ng.alwaldend.com"
    storage_repository = "Local storage"
    network            = "Pool-wide network 1"
    resource_set       = "src_infra_harbor"
  }
  network = {
    gateway       = "192.168.10.1"
    prefix_length = 24
  }
  nodes = { controlplane1 = local.node }
  patches = {
    controlplane = [
      file("${path.module}/config/reset-authentication.yaml"),
      yamlencode(local.authentication),
      yamlencode(local.api_rule),
      file("${path.module}/config/administrators.yaml"),
    ]
  }
}
