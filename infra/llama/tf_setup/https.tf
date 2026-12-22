resource "random_password" "web" {
  length  = 64
  special = false
}

resource "vault_kv_secret_v2" "web" {
  mount = "secrets"
  name  = "${local.vault_path}/web"
  data_json = jsonencode({
    username = local.web_username
    password = random_password.web.result
  })
  delete_all_versions = true
}

resource "vault_pki_secret_backend_cert" "rental" {
  backend               = local.tls.backend
  name                  = local.tls.role
  common_name           = local.tls.common_name
  exclude_cn_from_sans  = true
  ip_sans               = compact([vastai_instance.llama.public_ip])
  ttl                   = "${local.tls.ttl_seconds}s"
  auto_renew            = true
  min_seconds_remaining = 3600

  lifecycle {
    precondition {
      condition     = can(cidrnetmask("${vastai_instance.llama.public_ip}/32")) && local.https_url != null && local.ssh_host != null && local.ssh_port != null
      error_message = "The rental has no complete network assignment yet. Check the existing contract and retry the rental apply."
    }
    # Rotate even if a replacement rental reuses the same IP.
    replace_triggered_by = [vastai_instance.llama]
  }
}

locals {
  vault_path   = "alwaldend.com/vault1/approles/src_infra_llama"
  tls          = local.configuration.tls
  web_username = "llama"
  proxy = yamldecode(templatefile("${path.module}/traefik.yaml.tftpl", {
    chain = join("\n", [vault_pki_secret_backend_cert.rental.certificate, vault_pki_secret_backend_cert.rental.issuing_ca])
    key   = vault_pki_secret_backend_cert.rental.private_key
    login = "${local.web_username}:${random_password.web.bcrypt_hash}"
    port  = local.port
  }))
}

resource "terraform_data" "install_tls" {
  triggers_replace = [
    vastai_instance.llama.id,
    local.ssh_host,
    local.ssh_port,
    sha256(jsonencode(local.proxy)),
  ]

  provisioner "local-exec" {
    interpreter = ["/bin/bash", "-c"]
    command     = file("${path.module}/install_tls.sh")
    quiet       = true
    environment = {
      RENTAL_HOST = local.ssh_host
      RENTAL_PORT = tostring(local.ssh_port)
      TLS_BUNDLE  = sensitive(jsonencode(local.proxy))
    }
  }
}

resource "vault_kv_secret_v2" "endpoint" {
  depends_on = [terraform_data.install_tls]
  mount      = vault_kv_secret_v2.web.mount
  name       = "${local.vault_path}/endpoint"
  data_json = jsonencode({
    https_url = local.https_url
  })
  delete_all_versions = true
}
