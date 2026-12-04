variable "tool" {
  description = "Override the packaged executable path."
  type        = string
  default     = null
}

locals {
  tool = coalesce(var.tool, abspath("${path.module}/../../../tools/vault/cmd/ssh_key/ssh_key"))
}

variable "mount" {
  type = string
}

variable "path" {
  type = string
}

resource "terraform_data" "commit_signing" {
  provisioner "local-exec" {
    interpreter = [local.tool]
    command     = "ensure"
    environment = {
      VAULT_SSH_KEY_MOUNT = var.mount
      VAULT_SSH_KEY_PATH  = var.path
    }
  }
}

resource "terraform_data" "commit_signing_public" {
  depends_on = [terraform_data.commit_signing]

  provisioner "local-exec" {
    interpreter = [local.tool]
    command     = "publish"
    environment = {
      VAULT_SSH_KEY_MOUNT = var.mount
      VAULT_SSH_KEY_PATH  = var.path
    }
  }
}
