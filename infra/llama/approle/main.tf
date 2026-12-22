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

locals {
  tls            = jsondecode(file("${path.module}/../deployment.json")).tls
  web_login_path = "alwaldend.com/vault1/approles/src_infra_llama/web"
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

# Only the deployment AppRole can request server leaves. Never grant this
# capability to the rental or web credential readers.
resource "vault_pki_secret_backend_role" "rental" {
  backend            = local.tls.backend
  name               = local.tls.role
  ttl                = local.tls.ttl_seconds
  max_ttl            = local.tls.ttl_seconds
  allow_ip_sans      = true
  allowed_domains    = [local.tls.common_name]
  allow_bare_domains = true
  allow_subdomains   = false
  allow_localhost    = false
  allow_any_name     = false
  server_flag        = true
  client_flag        = false
  key_type           = "rsa"
  key_bits           = 2048
}

resource "vault_policy" "web_login_lifecycle" {
  name   = "src_infra_llama_web_login_lifecycle"
  policy = <<-EOT
    path "sys/mounts/${local.tls.backend}" {
      capabilities = ["read"]
    }

    path "${local.tls.backend}/issue/${vault_pki_secret_backend_role.rental.name}" {
      capabilities = ["update"]
    }

    path "secrets/metadata/${local.web_login_path}" {
      capabilities = ["read", "delete"]
    }

    path "secrets/metadata/alwaldend.com/vault1/approles/src_infra_llama/endpoint" {
      capabilities = ["read", "update", "delete"]
    }
  EOT
}

resource "vault_policy" "web_login_read" {
  name   = "src_infra_llama_web_login_read"
  policy = <<-EOT
    path "secrets/data/${local.web_login_path}" {
      capabilities = ["read"]
    }

    path "secrets/metadata/${local.web_login_path}" {
      capabilities = ["read"]
    }
  EOT
}

resource "vault_identity_group" "web_login_readers" {
  name             = "src_infra_llama_web_login_readers"
  type             = "internal"
  member_group_ids = [data.vault_identity_group.operators.group_id]
  policies         = [vault_policy.web_login_read.name]
}
