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

variable "rental_mode" {
  type        = string
  default     = null
  description = "Use the ComfyUI default (short) for cheaper downloads or long-running for a lower hourly price."
}

variable "hardware_profile" {
  type        = string
  description = "Rental hardware profile name from config.json. Null uses the configured default."
  default     = null

  validation {
    condition     = var.hardware_profile == null ? true : contains(keys(local.configuration.hardware_profiles), var.hardware_profile)
    error_message = "hardware_profile must be a hardware profile name defined in infra/image_gen/deployment.json."
  }
}

locals {
  configuration = jsondecode(file("${path.module}/../config.json"))
  hardware_name = var.hardware_profile == null ? local.configuration.hardware_profile : var.hardware_profile
  hardware      = local.configuration.hardware_profiles[local.hardware_name]
}

resource "random_password" "web" {
  length  = 48
  special = false
}

resource "vault_kv_secret_v2" "web" {
  mount = "secrets"
  name  = "alwaldend.com/vault1/approles/src_infra_image_gen/web"
  data_json = jsonencode({
    username = local.configuration.web_username
    password = random_password.web.result
  })
  delete_all_versions = true
}

module "imagegen" {
  source = "../../../projects/tf_modules/vastai_instance_imagegen_comfyui"

  # A failed Vault write must prevent creation of the paid instance.
  depends_on = [vault_kv_secret_v2.web]

  image               = local.configuration.image
  workspace_directory = local.configuration.workspace_directory
  access_mode         = "exposed"
  web_username        = local.configuration.web_username
  web_password        = random_password.web.result
  rental_mode         = var.rental_mode
  min_gpu_ram_gb      = local.hardware.min_gpu_ram_gb
  gpu_name            = try(local.hardware.gpu_name, null)
  disk_gb             = local.hardware.disk_gb
  max_hourly_price    = local.hardware.max_hourly_price
  label               = "src_infra_image_gen"
}

output "instance_id" {
  value = module.imagegen.instance_id
}

output "https_url" {
  value = module.imagegen.https_url
}

output "ssh_forward_command" {
  value = module.imagegen.ssh_forward_command
}

output "credentials_path" {
  value = "secrets/${vault_kv_secret_v2.web.name}"
}

output "ssh_host" {
  value = module.imagegen.ssh_host
}

output "ssh_port" {
  value = module.imagegen.ssh_port
}
