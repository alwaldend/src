variable "tool" {
  description = "Override the packaged executable path."
  type        = string
  default     = null
}

locals {
  tool = coalesce(var.tool, abspath("${path.module}/../../../tools/xo_config/cmd/xo_config/xo_config_/xo_config"))
}

variable "url" {
  type = string
}

variable "insecure" {
  type = bool
}

variable "host" {
  type = string
}

variable "name" {
  type = string
}

variable "share" {
  type = string
}

# Creation-only provider gap: no SR resource exists in xenorchestra 0.41.0.
# The helper preserves an owned matching SR and never deletes it on rollback.
resource "terraform_data" "runner_cache" {
  provisioner "local-exec" {
    interpreter = [local.tool]
    command     = "ensure-cache-storage"
    environment = {
      XOA_URL            = var.url
      XOA_INSECURE       = tostring(var.insecure)
      XO_CACHE_HOST      = var.host
      XO_CACHE_SR        = var.name
      XO_CACHE_SMB_SHARE = var.share
    }
    quiet = true
  }

  lifecycle {
    prevent_destroy = true
  }
}
