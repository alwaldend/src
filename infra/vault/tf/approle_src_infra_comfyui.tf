module "src_infra_comfyui_approle" {
  source = "../../../projects/tf_modules/vault_approle"
  name   = "src_infra_comfyui"
  member_entity_ids = [
    vault_identity_entity.simeonwarren.id,
  ]
  secrets                    = vault_mount.secrets.path
  backend                    = vault_auth_backend.approle.path
  backend_accessor           = vault_auth_backend.approle.accessor
  disable_yc_folder_policy   = true
  allow_member_secret_access = true
  policies = [
    vault_policy.comfyui_web_lifecycle.name,
    vault_policy.comfyui_tls.name,
  ]
}

# The role's standard namespace policy permits soft deletion only. This root
# owns the web login and needs metadata deletion for delete_all_versions=true.
# Exact-path capabilities replace the wildcard grant, so retain metadata reads.
resource "vault_policy" "comfyui_web_lifecycle" {
  name   = "src_infra_comfyui_web_lifecycle"
  policy = <<-EOT
    path "${vault_mount.secrets.path}/metadata/alwaldend.com/vault1/approles/src_infra_comfyui/web" {
      capabilities = ["read", "delete"]
    }
  EOT
}

locals {
  comfyui_tls = jsondecode(file("${path.module}/../../comfyui/deployment.json")).tls
}

resource "vault_pki_secret_backend_role" "comfyui" {
  backend            = module.pki_ica_servers.backend
  name               = local.comfyui_tls.role
  ttl                = local.comfyui_tls.ttl_seconds
  max_ttl            = local.comfyui_tls.ttl_seconds
  allow_ip_sans      = true
  allowed_domains    = [local.comfyui_tls.common_name]
  allow_bare_domains = true
  allow_subdomains   = false
  allow_localhost    = false
  allow_any_name     = false
  server_flag        = true
  client_flag        = false
  key_type           = "rsa"
  key_bits           = 2048

  lifecycle {
    precondition {
      condition     = local.comfyui_tls.backend == module.pki_ica_servers.backend
      error_message = "ComfyUI must use the Alwaldend server issuer."
    }
  }
}

resource "vault_policy" "comfyui_tls" {
  name   = "src_infra_comfyui_tls"
  policy = <<-EOT
    path "sys/mounts/${module.pki_ica_servers.backend}" {
      capabilities = ["read"]
    }

    path "${module.pki_ica_servers.backend}/issue/${vault_pki_secret_backend_role.comfyui.name}" {
      capabilities = ["update"]
    }
  EOT
}
