variable "gateway_identity_path" {
  description = "Vault KV path for gateway identity metadata in the administration AppRole namespace."
  type        = string
}

locals {
  gateway_role     = "${local.name}_gateway"
  gateway_username = "terraform-gateway"
}

resource "vault_identity_oidc_key" "gateway" {
  name      = local.gateway_role
  algorithm = "RS256"
}

resource "vault_identity_oidc_role" "gateway" {
  name      = local.gateway_role
  key       = vault_identity_oidc_key.gateway.name
  client_id = local.gateway_role
  ttl       = 3600
  template  = jsonencode({ preferred_username = local.gateway_username })
}

resource "vault_identity_oidc_key_allowed_client_id" "gateway" {
  key_name          = vault_identity_oidc_key.gateway.name
  allowed_client_id = vault_identity_oidc_role.gateway.client_id
}

resource "vault_policy" "gateway_token" {
  name   = local.gateway_role
  policy = <<-EOT
    path "identity/oidc/token/${vault_identity_oidc_role.gateway.name}" {
      capabilities = ["read"]
    }

    path "${module.approle.secret_mount}/data/${var.gateway_identity_path}" {
      capabilities = ["read"]
    }
  EOT
}

resource "vault_kv_secret_v2" "gateway_identity" {
  mount = module.approle.secret_mount
  name  = var.gateway_identity_path
  data_json = jsonencode({
    audience    = vault_identity_oidc_role.gateway.client_id
    provider_id = "gateway-terraform"
    subject     = module.approle.entity_id
    username    = local.gateway_username
  })
}
