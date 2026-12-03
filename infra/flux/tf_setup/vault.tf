provider "vault" {
  skip_child_token = true
}

variable "talos_config_path" {
  description = "Vault KV path for the Flux Talos management client configuration."
  type        = string
}

locals {
  access_config = jsonencode({
    talosconfig         = data.talos_client_configuration.flux.talos_config
    kubernetes_endpoint = local.kubernetes_endpoint
    kubernetes_ca       = base64decode(talos_machine_secrets.flux.machine_secrets.certs.k8s.cert)
  })
}

resource "vault_kv_secret_v2" "talos" {
  mount        = "secrets"
  name         = var.talos_config_path
  data_json_wo = local.access_config

  # Vault's write-only field needs a new revision whenever its contents change.
  data_json_wo_version = parseint(substr(sha256(local.access_config), 0, 12), 16)
}
