variable "harbor_url" {
  type        = string
  description = "Harbor url"
  default     = "https://harbor.alwaldend.com"
}

variable "vault_host" {
  type        = string
  description = "Vault host"
  default     = "vault.alwaldend.com:8200"
}
