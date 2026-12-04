variable "tool" {
  description = "Override the packaged executable path."
  type        = string
  default     = null
}

locals {
  tool = coalesce(var.tool, abspath("${path.module}/../../../tools/forgejo/cmd/runner_registration/runner_registration"))
}

variable "registrations" {
  type = map(object({
    repository = string
    name       = string
    mount      = string
    path       = string
  }))
}

resource "terraform_data" "runners" {
  for_each = var.registrations

  provisioner "local-exec" {
    interpreter = [local.tool]
    command     = "ensure"
    environment = {
      FORGEJO_RUNNER_REPOSITORY  = each.value.repository
      FORGEJO_RUNNER_NAME        = each.value.name
      FORGEJO_RUNNER_VAULT_MOUNT = each.value.mount
      FORGEJO_RUNNER_VAULT_PATH  = each.value.path
    }
  }
}
