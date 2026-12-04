variable "tool" {
  description = "Override the packaged executable path."
  type        = string
  default     = null
}

locals {
  packaged_tool = "${path.module}/../../../tools/forgejo/cmd/push_mirror/push_mirror"
  legacy_tool   = "../../../tools/forgejo/cmd/push_mirror/push_mirror"
  # Preserve the recorded path when the caller uses the original root layout.
  tool = coalesce(var.tool, abspath(local.legacy_tool) == abspath(local.packaged_tool) ? local.legacy_tool : local.packaged_tool)
}

variable "mirrors" {
  type = map(object({
    repository_key = string
    repository     = string
    forge          = string
    url_from_vault = bool
    destination    = string
    username       = string
    vault_path     = string
    branch_filter  = string
  }))
}

resource "terraform_data" "push_mirror" {
  for_each = var.mirrors

  triggers_replace = each.value.branch_filter

  input = {
    tool = local.tool
    environment = {
      FORGEJO_MIRROR_REPOSITORY  = each.value.repository
      FORGEJO_MIRROR_DESTINATION = each.value.url_from_vault ? "" : each.value.forge
      FORGEJO_MIRROR_TARGET      = each.value.destination == null ? "" : each.value.destination
      FORGEJO_MIRROR_USERNAME    = each.value.username
      FORGEJO_MIRROR_VAULT_PATH  = each.value.vault_path
    }
  }

  lifecycle {
    precondition {
      condition     = each.value.url_from_vault || each.value.destination != null
      error_message = "The catalog must declare a compatible push mirror destination for ${each.key}."
    }

    precondition {
      condition     = each.key == "${each.value.repository_key}:${each.value.forge}" && trimspace(each.value.username) != ""
      error_message = "Use the repository:forge key and specify a mirror username for ${each.key}."
    }
  }

  provisioner "local-exec" {
    interpreter = [abspath(self.input.tool)]
    command     = "ensure"
    environment = merge(self.input.environment, {
      FORGEJO_MIRROR_BRANCH_FILTER = self.triggers_replace
    })
  }

  provisioner "local-exec" {
    when        = destroy
    interpreter = [abspath(self.input.tool)]
    command     = "remove"
    environment = self.input.environment
  }
}
