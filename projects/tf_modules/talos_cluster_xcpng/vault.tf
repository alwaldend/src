variable "vault" {
  description = "KV v2 mount and secret path relative to the mount, without the data/ API prefix."
  type = object({
    mount = optional(string, "secrets")
    path  = string
  })

  validation {
    condition     = trim(var.vault.mount, "/ ") != "" && trim(var.vault.path, "/ ") != ""
    error_message = "Supply a Vault mount and a dedicated path for this cluster."
  }
}

locals {
  kubernetes_ca = base64decode(talos_machine_secrets.this.machine_secrets.certs.k8s.cert)
  access_config = jsonencode({
    talos_ca      = talos_machine_secrets.this.client_configuration.ca_certificate
    talos_crt     = talos_machine_secrets.this.client_configuration.client_certificate
    talos_key     = talos_machine_secrets.this.client_configuration.client_key
    kubernetes_ca = local.kubernetes_ca
  })
}

resource "vault_kv_secret_v2" "talos" {
  mount        = var.vault.mount
  name         = var.vault.path
  data_json_wo = local.access_config

  # Request a write only when the generated access material changes.
  data_json_wo_version = parseint(substr(sha256(local.access_config), 0, 12), 16)
}
