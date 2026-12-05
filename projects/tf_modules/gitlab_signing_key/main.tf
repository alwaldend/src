variable "tool" {
  description = "Override the packaged executable path."
  type        = string
  default     = null
}

locals {
  tool = coalesce(var.tool, abspath("${path.module}/../../../tools/gitlab/cmd/signing_key/signing_key"))
}

variable "api_url" {
  type = string
}

variable "title" {
  type = string
}

variable "public_key" {
  type = string
}

resource "terraform_data" "forgejo_signing_key" {
  triggers_replace = trimspace(var.public_key)

  provisioner "local-exec" {
    interpreter = [local.tool]
    command     = "ensure"
    environment = {
      GITLAB_API_URL            = var.api_url
      GITLAB_SIGNING_KEY_TITLE  = var.title
      GITLAB_SIGNING_PUBLIC_KEY = self.triggers_replace
    }
  }
}
