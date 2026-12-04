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

module "signing_key" {
  source = "../../tf_modules/gitlab_signing_key"

  api_url    = local.gitlab_api_url
  title      = "Forgejo commit signing"
  public_key = var.forgejo_signing_public_key

  depends_on = [gitlab_user_sshkey.vault_user]
}

moved {
  from = terraform_data.forgejo_signing_key
  to   = module.signing_key.terraform_data.forgejo_signing_key
}
