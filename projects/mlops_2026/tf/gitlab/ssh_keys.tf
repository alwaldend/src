data "vault_generic_secret" "bot_identity" {
  path = "identity/entity/name/simeonwarrenbot"
}

locals {
  bot_ssh_public_key = try(trimspace(jsondecode(data.vault_generic_secret.bot_identity.data_json).metadata.sshpubkey), "")
}

resource "gitlab_user_sshkey" "vault_user" {
  title = "Vault simeonwarrenbot"
  key   = local.bot_ssh_public_key

  lifecycle {
    create_before_destroy = true

    precondition {
      condition     = can(regex("^ssh-ed25519 [A-Za-z0-9+/]+={0,2}( [^\\r\\n]*)?$", local.bot_ssh_public_key))
      error_message = "The Vault simeonwarrenbot entity must have an Ed25519 public key in sshpubkey."
    }
  }
}

variable "forgejo_signing_public_key" {
  description = "Forgejo public signing key supplied from the project's read-only Vault KV entry."
  type        = string
}

resource "terraform_data" "forgejo_signing_key" {
  triggers_replace = trimspace(var.forgejo_signing_public_key)

  depends_on = [gitlab_user_sshkey.vault_user]

  provisioner "local-exec" {
    interpreter = [abspath("${path.module}/../../../../tools/gitlab/cmd/signing_key/signing_key")]
    command     = "ensure"
    environment = {
      GITLAB_API_URL            = local.gitlab_api_url
      GITLAB_SIGNING_KEY_TITLE  = "Forgejo commit signing"
      GITLAB_SIGNING_PUBLIC_KEY = self.triggers_replace
    }
  }
}
