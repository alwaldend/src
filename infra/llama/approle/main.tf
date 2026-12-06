terraform {
  required_providers {
    vault = {
      source = "hashicorp/vault"
    }
  }
}

provider "vault" {
  skip_child_token = true
}

data "vault_auth_backend" "approle" {
  path = "approle"
}

data "vault_identity_group" "operators" {
  group_name = "global_admins"
}

module "approle" {
  source                   = "../../../projects/tf_modules/vault_approle"
  name                     = "src_infra_llama"
  member_group_ids         = [data.vault_identity_group.operators.group_id]
  secrets                  = "secrets"
  disable_yc_folder_policy = true
  backend                  = data.vault_auth_backend.approle.path
  backend_accessor         = data.vault_auth_backend.approle.accessor
  policies                 = [vault_policy.web_login_lifecycle.name]
}

resource "vault_policy" "web_login_lifecycle" {
  name   = "src_infra_llama_web_login_lifecycle"
  policy = <<-EOT
    path "secrets/metadata/alwaldend.com/vault1/approles/src_infra_llama/web" {
      capabilities = ["read", "delete"]
    }
  EOT
}
