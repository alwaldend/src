terraform {
  required_providers {
    vastai = {
      source  = "alwaldend/vastai"
      version = "0.0.0-dev"
    }
    vault = {
      source  = "hashicorp/vault"
      version = ">= 5"
    }
    random = {
      source  = "hashicorp/random"
      version = "3.9.1"
    }
  }
}

provider "vastai" {}
provider "vault" {
  skip_child_token = true
}
provider "random" {}

variable "release" {
  type        = bool
  description = "Skip the marketplace lookup when tf.release destroys the rental."
  default     = false
  nullable    = false
}

variable "rental_mode" {
  type        = string
  default     = "short"
  nullable    = false
  description = "Use the ComfyUI default (short) for cheaper downloads or long-running for a lower hourly price."
}

variable "hardware_profile" {
  type        = string
  description = "Rental hardware profile name from config.json. Null uses the configured default."
  default     = null

  validation {
    condition     = var.hardware_profile == null ? true : contains(keys(local.configuration.hardware_profiles), var.hardware_profile)
    error_message = "hardware_profile must be a hardware profile name defined in infra/comfyui/deployment.json."
  }
}

variable "model_profile" {
  type        = string
  default     = null
  description = "Worker model profile. Null selects the deployment default."

  validation {
    condition     = var.model_profile == null ? true : contains(keys(local.configuration.model_profiles), var.model_profile)
    error_message = "Choose a registered ComfyUI model profile."
  }
}

locals {
  configuration = jsondecode(file("${path.module}/../config.json"))
  model_name    = coalesce(var.model_profile, local.configuration.model_profile)
  gated         = try(local.configuration.model_profiles[local.model_name].installation.gated, false)
  hardware_name = var.hardware_profile == null ? local.configuration.hardware_profile : var.hardware_profile
  hardware      = local.configuration.hardware_profiles[local.hardware_name]
}

resource "random_password" "web" {
  length  = 48
  special = false
}

resource "vault_kv_secret_v2" "web" {
  mount = "secrets"
  name  = "alwaldend.com/vault1/approles/src_infra_comfyui/web"
  data_json = jsonencode({
    username = local.configuration.web_username
    password = random_password.web.result
  })
  delete_all_versions = true
}

data "vault_kv_secret_v2" "huggingface" {
  count = local.gated ? 1 : 0
  mount = vault_kv_secret_v2.web.mount
  name  = "alwaldend.com/vault1/approles/src_infra_comfyui/huggingface"

  lifecycle {
    postcondition {
      condition     = try(trimspace(self.data.token) != "", false)
      error_message = "The selected profile requires a Hugging Face read token."
    }
  }
}

module "offer" {
  source            = "../../../projects/tf_modules/vastai_offer"
  count             = var.release ? 0 : 1
  allow_empty       = true
  rental_mode       = var.rental_mode
  min_gpu_ram_gb    = local.hardware.min_gpu_ram_gb
  gpu_name          = try(local.hardware.gpu_name, null)
  disk_gb           = local.hardware.disk_gb
  max_hourly_price  = local.hardware.max_hourly_price
  direct_port_count = 2
}

resource "vastai_instance" "comfyui" {
  # Reject missing gated credentials before creating paid capacity.
  depends_on = [vault_kv_secret_v2.web, data.vault_kv_secret_v2.huggingface]

  offer_id       = one(module.offer[*].id)
  image          = local.configuration.image
  disk_gb        = local.hardware.disk_gb
  label          = "src_infra_comfyui"
  runtype        = "args"
  onstart        = ""
  docker_options = trimspace(templatefile("${path.module}/../docker_options.tftpl", { profile = local.model_name }))
  wait_for_ip    = true
  wait_for_ports = ["22/tcp", "7860/tcp"]

  lifecycle {
    # Keep the contracted offer even if the market changes or has no spare GPU.
    ignore_changes = [offer_id]
  }
}

locals {
  host      = vastai_instance.comfyui.public_ip
  port      = try(vastai_instance.comfyui.mapped_ports["22/tcp"], null)
  https_url = try("https://${local.host}:${vastai_instance.comfyui.mapped_ports["7860/tcp"]}", null)
}

output "instance_id" {
  value = vastai_instance.comfyui.id
}

output "https_url" {
  depends_on = [terraform_data.install_tls]
  value      = local.https_url
}

output "ssh_forward_command" {
  value = local.host == null || local.port == null ? null : format(
    "ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:7860:127.0.0.1:%d -p %d root@'%s'",
    local.configuration.port, local.port, replace(local.host, "'", "'\\''"),
  )
}

output "credentials_path" {
  value = "secrets/${vault_kv_secret_v2.web.name}"
}

output "ssh_host" {
  value = local.host
}

output "ssh_port" {
  value = local.port
}
