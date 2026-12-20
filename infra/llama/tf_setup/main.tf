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

variable "image" {
  type        = string
  nullable    = false
  description = "Pinned Vast.ai base image with the native llama launcher and CUDA 12 libraries."
  validation {
    condition     = can(regex("^vastai/llama-cpp:(b[0-9]+[A-Za-z0-9._-]*|[A-Za-z0-9._-]+@sha256:[a-f0-9]{64})$", var.image)) || can(regex("^vastai/llama-cpp@sha256:[a-f0-9]{64}$", var.image))
    error_message = "Use a Vast.ai llama-cpp build tag or a SHA-256 digest."
  }
}

variable "model" {
  type        = string
  default     = null
  description = "Model profile name or public Hugging Face GGUF identifier with optional quantization. Null uses the configured default profile."
}

variable "context_size" {
  type        = number
  default     = 262144
  nullable    = false
  description = "Context tokens for one llama.cpp session."
  validation {
    condition     = var.context_size >= 1 && floor(var.context_size) == var.context_size
    error_message = "Context size must be a positive whole number of tokens."
  }
}

variable "gpu_name" {
  type        = string
  default     = null
  description = "Optional exact Vast.ai GPU model for offer selection, for example RTX PRO 5000."
}

locals {
  configuration = jsondecode(file("${path.module}/../deployment.json"))
  profile_identifiers = {
    for name, profile in local.configuration.model_profiles :
    name => join(":", compact([profile.repository, try(profile.quantization, null)]))
  }
  default_model    = local.profile_identifiers[local.configuration.model_profile]
  model_identifier = var.model == null ? local.default_model : lookup(local.profile_identifiers, var.model, var.model)
  is_deepseek      = split(":", local.model_identifier)[0] == local.configuration.model_profiles.deepseek.repository
  disk_gb          = local.is_deepseek ? 350 : 100
  max_hourly_price = local.is_deepseek ? 1.05 : null
  gpu_arguments    = local.is_deepseek ? "-ngl all --cpu-moe" : "-ngl all"
  web_username     = "llama"
}

resource "random_password" "web" {
  length  = 64
  special = false
}

resource "vault_kv_secret_v2" "web" {
  mount = "secrets"
  name  = "alwaldend.com/vault1/approles/src_infra_llama/web"
  data_json = jsonencode({
    username = local.web_username
    password = random_password.web.result
  })
  delete_all_versions = true
}

module "llama" {
  # Store the generated login before creating the paid rental.
  depends_on = [vault_kv_secret_v2.web]

  source           = "../../../projects/tf_modules/vastai_instance"
  image            = var.image
  access_mode      = "exposed"
  web_username     = local.web_username
  web_password     = random_password.web.result
  min_gpu_ram_gb   = 47
  gpu_name         = var.gpu_name
  disk_gb          = local.disk_gb
  max_hourly_price = local.max_hourly_price
  local_port       = 18000
  label            = "src_infra_llama"

  runtime = {
    service            = "llama"
    port               = 18000
    arguments_variable = "LLAMA_ARGS"
    arguments          = "--host 127.0.0.1 --port 18000 --no-mmproj --jinja --load-mode mmap --lazy-mode auto ${local.gpu_arguments} -c ${var.context_size} -np 1"
    model_root         = "/workspace/models"
    model_directories  = {}
    model_environment  = { LLAMA_MODEL = local.model_identifier }
    portal_name        = "Llama.cpp"
  }
}

resource "vault_kv_secret_v2" "endpoint" {
  mount = vault_kv_secret_v2.web.mount
  name  = "alwaldend.com/vault1/approles/src_infra_llama/endpoint"
  data_json = jsonencode({
    https_url = module.llama.https_url
  })
  delete_all_versions = true
}

output "instance_id" {
  value = module.llama.instance_id
}

output "ssh_forward_command" {
  value = module.llama.ssh_forward_command
}

output "local_url" {
  value = module.llama.local_url
}

output "https_url" {
  value = module.llama.https_url
}

output "credentials_path" {
  value = "${vault_kv_secret_v2.web.mount}/${vault_kv_secret_v2.web.name}"
}
