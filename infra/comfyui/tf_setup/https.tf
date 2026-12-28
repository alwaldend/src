resource "vault_pki_secret_backend_cert" "rental" {
  backend               = local.configuration.tls.backend
  name                  = local.configuration.tls.role
  common_name           = local.configuration.tls.common_name
  exclude_cn_from_sans  = true
  ip_sans               = compact([local.host])
  ttl                   = "${local.configuration.tls.ttl_seconds}s"
  auto_renew            = true
  min_seconds_remaining = 3600

  lifecycle {
    precondition {
      condition     = can(cidrnetmask("${local.host}/32")) && local.https_url != null && local.port != null
      error_message = "Wait for the rental's public IP and direct SSH and HTTPS mappings before issuing a certificate."
    }
    replace_triggered_by = [vastai_instance.comfyui]
  }
}

locals {
  tls_bundle = {
    certificate = vault_pki_secret_backend_cert.rental.certificate
    issuing_ca  = vault_pki_secret_backend_cert.rental.issuing_ca
    private_key = vault_pki_secret_backend_cert.rental.private_key
    token       = local.gated ? data.vault_kv_secret_v2.huggingface[0].data.token : ""
    login       = "${local.configuration.web_username}:${random_password.web.bcrypt_hash}"
  }
}

resource "terraform_data" "install_tls" {
  triggers_replace = [
    vastai_instance.comfyui.id,
    local.host,
    local.port,
    sha256(jsonencode(local.tls_bundle)),
  ]

  provisioner "local-exec" {
    interpreter = ["/bin/bash", "-c"]
    command     = file("${path.module}/../install_tls.sh")
    quiet       = true
    environment = {
      RENTAL_HOST = local.host
      RENTAL_PORT = tostring(local.port)
      TLS_BUNDLE  = sensitive(jsonencode(local.tls_bundle))
    }
  }
}
