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
  default     = null
  description = "Optional versioned worker image or immutable digest. Defaults to the Docker Hub release."
  validation {
    condition     = var.image == null ? true : can(regex("^(docker[.]io|forgejo[.]alwaldend[.]com)/alwaldend/infra_llama(:b[0-9]+|@sha256:[a-f0-9]{64})$", var.image))
    error_message = "Use an alwaldend/infra_llama release or a SHA-256 digest."
  }
}

variable "gpu_name" {
  type        = string
  default     = null
  description = "Optional exact Vast.ai GPU model for offer selection, for example RTX PRO 5000."
}

locals {
  configuration = jsondecode(file("${path.module}/../deployment.json"))
  release       = jsondecode(file("${path.module}/../image/images.json"))
  image         = coalesce(var.image, one([for tag in local.release.tags : tag if startswith(tag, "docker.io/")]))
  port          = 18000
}

module "offer" {
  source            = "../../../projects/tf_modules/vastai_offer"
  min_gpu_ram_gb    = 47
  gpu_name          = var.gpu_name
  disk_gb           = local.disk_gb
  max_hourly_price  = local.max_hourly_price
  direct_port_count = 2
}

locals {
  # Vast's SSH mode overrides ENTRYPOINT. Quote each public argument separately.
  command = concat(["env", "LLAMA_ASSETS=${jsonencode(local.assets)}", local.release.entrypoint], local.arguments)
  launch  = join(" ", [for arg in local.command : "'${replace(arg, "'", "'\\''")}'"])
}

resource "vastai_instance" "llama" {
  depends_on = [vault_kv_secret_v2.web]

  offer_id         = module.offer.id
  image            = local.image
  disk_gb          = local.disk_gb
  label            = "src_infra_llama"
  runtype          = "ssh_direct"
  docker_options   = "-p 7860:7860"
  wait_for_ip      = true
  wait_for_port    = "7860/tcp"
  compress_onstart = true
  onstart          = <<-SH
    umask 077
    nohup ${local.launch} </dev/null >/var/log/vast-service.log 2>&1 &
  SH

  lifecycle {
    # Marketplace changes must not replace an existing paid contract.
    ignore_changes = [offer_id]
  }
}

locals {
  ssh_host  = vastai_instance.llama.ssh_host
  ssh_port  = vastai_instance.llama.ssh_port
  https_url = try("https://${vastai_instance.llama.public_ip}:${vastai_instance.llama.mapped_ports["7860/tcp"]}", null)
}

output "instance_id" {
  value = vastai_instance.llama.id
}

output "ssh_forward_command" {
  value = local.ssh_host == null || local.ssh_port == null ? null : format(
    "ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:%d:127.0.0.1:%d -p %d root@'%s'",
    local.port, local.port, local.ssh_port, replace(local.ssh_host, "'", "'\"'\"'"),
  )
}

output "local_url" {
  value = "http://127.0.0.1:${local.port}"
}

output "https_url" {
  value = local.https_url
}

output "credentials_path" {
  value = "${vault_kv_secret_v2.web.mount}/${vault_kv_secret_v2.web.name}"
}
