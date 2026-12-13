terraform {
  required_providers {
    vastai = {
      source  = "alwaldend/vastai"
      version = "0.0.0-dev"
    }
  }
}

provider "vastai" {}

variable "model_profile" {
  type        = string
  default     = null
  description = "Model profile from deployment.json. Omit to use the project default."
  validation {
    condition = (
      contains(local.valid_models, var.model_profile == null ? local.configuration.model_profile : var.model_profile) &&
      can(regex("^vllm/vllm-omni(:v[0-9]+[.][0-9]+[.][0-9]+|@sha256:[a-f0-9]{64})$", local.configuration.image)) &&
      can(regex("^[0-9]+[.][0-9]+[.][0-9]+$", local.configuration.gguf_plugin_version))
    )
    error_message = "Choose a valid model_profile from infra/vllm/deployment.json with compatible GGUF and tool settings."
  }
}

variable "hardware_profile" {
  type        = string
  default     = null
  description = "Hardware profile from deployment.json. Omit to use the project default."
  validation {
    condition     = contains(keys(local.configuration.hardware_profiles), var.hardware_profile == null ? local.configuration.hardware_profile : var.hardware_profile)
    error_message = "Choose a hardware_profile defined in infra/vllm/deployment.json."
  }
}

locals {
  configuration = jsondecode(file("${path.module}/../deployment.json"))
  model         = local.configuration.model_profiles[var.model_profile == null ? local.configuration.model_profile : var.model_profile]
  hardware      = local.configuration.hardware_profiles[var.hardware_profile == null ? local.configuration.hardware_profile : var.hardware_profile]

  repository_pattern = "^[A-Za-z0-9_][A-Za-z0-9_.-]*/[A-Za-z0-9_][A-Za-z0-9_.-]*$"
  valid_models = [
    for name, profile in local.configuration.model_profiles : name if(
      can(regex(local.repository_pattern, profile.repository)) &&
      (!can(profile.tool_call_parser) || can(regex("^[A-Za-z0-9_][A-Za-z0-9_-]*$", profile.tool_call_parser))) &&
      (!can(profile.deploy_config) || can(regex("^[A-Za-z0-9_-]+[.]yaml$", profile.deploy_config))) &&
      (!can(profile.gguf_model) || (
        !can(profile.tool_call_parser) &&
        can(regex("^[A-Za-z0-9_][A-Za-z0-9_.-]*/[A-Za-z0-9_][A-Za-z0-9_.-]*(:[A-Za-z0-9_]+|(/[A-Za-z0-9_][A-Za-z0-9_.-]*)+[.]gguf)$", profile.gguf_model))
      ))
    )
  ]

  gguf_model    = try(local.model.gguf_model, null)
  parser        = try(local.model.tool_call_parser, null)
  deploy_config = try(local.model.deploy_config, null)
  port          = 8000
  command       = "vllm serve ${local.model.repository} --omni --host 127.0.0.1 --port ${local.port}"
  prepare = local.gguf_model == null ? [] : [
    "uv", "pip", "install", "--python", "python3", "--only-binary", ":all:", "vllm-gguf-plugin==${local.configuration.gguf_plugin_version}",
  ]
  args = concat(
    local.deploy_config == null ? [] : ["--deploy-config", "/app/vllm-omni/vllm_omni/deploy/${local.deploy_config}"],
    local.gguf_model == null ? [] : [
      "--diffusion-quantization-config", jsonencode({ method = "gguf", gguf_model = local.gguf_model }),
    ],
    local.parser == null ? [] : ["--enable-auto-tool-choice", "--tool-call-parser", local.parser],
  )
}

module "vllm" {
  source           = "../../../projects/tf_modules/vastai_instance"
  image            = local.configuration.image
  label            = "src_infra_vllm"
  gpu_name         = try(local.hardware.gpu_name, null)
  min_gpu_ram_gb   = local.hardware.min_gpu_ram_gb
  disk_gb          = local.hardware.disk_gb
  max_hourly_price = local.hardware.max_hourly_price
  access_mode      = "ssh_only"
  local_port       = local.port
  ssh_service = {
    command = local.command
    args    = local.args
    prepare = local.prepare
    port    = local.port
  }
}

output "instance_id" {
  value = module.vllm.instance_id
}

output "ssh_forward_command" {
  value = module.vllm.ssh_forward_command
}

output "local_url" {
  value = module.vllm.local_url
}
