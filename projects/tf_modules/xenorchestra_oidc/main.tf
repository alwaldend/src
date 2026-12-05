terraform {
  required_providers {
    external = {
      source = "hashicorp/external"
    }
  }
}

variable "tool" {
  description = "Override the packaged executable path."
  type        = string
  default     = null
}

locals {
  tool = coalesce(var.tool, abspath("${path.module}/../../../tools/xo_config/cmd/xo_config/xo_config_/xo_config"))
}

variable "url" {
  type = string
}

variable "insecure" {
  type = bool
}

variable "discovery_url" {
  type = string
}

variable "admin_group" {
  type = string
}

variable "configuration" {
  type      = string
  sensitive = true
}

variable "authorization" {
  type = string
}

# The upstream provider has no plugin resource. Reconcile through XO's
# JSON-RPC API when configuration changes, without invoking a shell.
resource "terraform_data" "oidc" {
  triggers_replace = [
    sha256(var.configuration),
    sha256(var.authorization),
    filesha256(local.tool),
  ]

  provisioner "local-exec" {
    interpreter = [local.tool]
    command     = "apply-oidc"
    environment = {
      XOA_URL               = var.url
      XOA_INSECURE          = tostring(var.insecure)
      XO_OIDC_CONFIGURATION = var.configuration
      XO_OIDC_AUTHORIZATION = var.authorization
    }
    quiet = true
  }
}

# XO creates provider-owned users during their first OIDC login. Bind exact
# identities: AppRole groups can contain other service entities.
# Run the OIDC configuration/bootstrap apply before this full configuration.
data "external" "oidc_identities" {
  program = [local.tool, "oidc-identities"]
  query = {
    admin_group = var.admin_group
    url         = var.url
    insecure    = tostring(var.insecure)
    issuer      = trimsuffix(var.discovery_url, "/.well-known/openid-configuration")
  }
}

output "identities" {
  description = "Read-only Xen Orchestra identity and ACL lookup result."
  value       = data.external.oidc_identities.result
}
