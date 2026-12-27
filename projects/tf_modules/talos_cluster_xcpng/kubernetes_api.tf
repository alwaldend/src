variable "flux_disabled" {
  description = "Skip the Flux issuer lookup, JWT authenticator and API allowlist entry. Set on the Flux cluster itself."
  type        = bool
  default     = false
  nullable    = false

  validation {
    condition = var.flux_disabled || (
      can(regex("^[a-z0-9]([a-z0-9-]*[a-z0-9])?$", var.cluster_name)) &&
      length(var.cluster_name) <= 54 &&
      !startswith(var.cluster_name, "kube-") && var.cluster_name != "default"
    )
    error_message = "Use a non-reserved namespace label with room for the -deployer suffix (54 characters maximum)."
  }
}

variable "flux_admin" {
  description = "Grant the dedicated Flux deployer cluster-admin on this destination."
  type        = bool
  default     = false
  nullable    = false

  validation {
    condition     = !var.flux_admin || !var.flux_disabled
    error_message = "Flux administration requires Flux trust. Do not enable both flux_admin and flux_disabled."
  }
}

variable "kubernetes_api" {
  description = "Control-plane API settings. An empty allowlist leaves firewall policy to caller patches."
  type = object({
    allowed_subnets  = optional(list(string), [])
    issuer_discovery = optional(bool, false)
    vault_oidc = optional(object({
      issuer   = string
      audience = string
    }))
  })
  default  = {}
  nullable = false
}

data "vault_kv_secret_v2" "flux" {
  count = var.flux_disabled ? 0 : 1
  mount = local.flux_path.mount
  name  = local.flux_path.name
}

locals {
  # Talos can retain inline bindings until manifest sync. Keep the ordinary user
  # distinct so it cannot match an old administrator binding after a downgrade.
  flux_prefix   = var.flux_admin ? "flux-admin:" : "flux:"
  flux_subject  = "system:serviceaccount:${var.cluster_name}:${var.cluster_name}-deployer"
  flux_username = var.flux_disabled ? null : "${local.flux_prefix}${local.flux_subject}"
  flux_path     = jsondecode(file("${path.module}/flux.json"))
  flux          = var.flux_disabled ? null : data.vault_kv_secret_v2.flux[0].data
  vault_oidc    = var.kubernetes_api.vault_oidc
  anonymous_paths = concat(
    ["/livez", "/readyz"],
    var.kubernetes_api.issuer_discovery ? ["/.well-known/openid-configuration", "/openid/v1/jwks"] : [],
  )
  authenticators = concat(
    local.vault_oidc == null ? [] : [{
      issuer = {
        url                  = local.vault_oidc.issuer
        audiences            = [local.vault_oidc.audience]
        certificateAuthority = file("${path.module}/../../../data/ssl/alwaldend.com/pki_ca_servers.crt")
      }
      claimMappings = {
        username = { claim = "sub", prefix = "vault:" }
        groups   = { claim = "groups", prefix = "vault:" }
      }
    }],
    var.flux_disabled ? [] : [{
      issuer = {
        url                  = local.flux.issuer
        audiences            = [var.cluster_name]
        certificateAuthority = local.flux.kubernetes_ca
      }
      claimValidationRules = [{
        claim         = "sub"
        requiredValue = local.flux_subject
      }]
      claimMappings = {
        username = { claim = "sub", prefix = local.flux_prefix }
      }
    }],
  )
  api_subnets = distinct(concat(
    var.kubernetes_api.allowed_subnets,
    var.flux_disabled ? [] : ["${local.flux.address}/32"],
  ))
  api_patches = concat(
    length(local.authenticators) == 0 && !var.kubernetes_api.issuer_discovery ? [] : [
      file("${path.module}/config/reset-authentication.yaml"),
      yamlencode({
        apiVersion = "v1alpha1"
        kind       = "KubeAuthenticationConfig"
        configuration = {
          apiVersion = "apiserver.config.k8s.io/v1"
          kind       = "AuthenticationConfiguration"
          anonymous = {
            enabled    = true
            conditions = [for path in local.anonymous_paths : { path = path }]
          }
          jwt = local.authenticators
        }
      }),
    ],
    var.flux_admin ? [yamlencode({
      apiVersion = "v1alpha1"
      kind       = "KubeInlineManifestConfig"
      name       = "flux-deployer"
      manifest = yamlencode({
        apiVersion = "rbac.authorization.k8s.io/v1"
        kind       = "ClusterRoleBinding"
        metadata   = { name = "flux-deployer" }
        roleRef    = { apiGroup = "rbac.authorization.k8s.io", kind = "ClusterRole", name = "cluster-admin" }
        subjects   = [{ apiGroup = "rbac.authorization.k8s.io", kind = "User", name = local.flux_username }]
      })
    })] : [],
    length(var.kubernetes_api.allowed_subnets) == 0 ? [] : [yamlencode({
      apiVersion   = "v1alpha1"
      kind         = "NetworkRuleConfig"
      name         = "kubernetes-api"
      portSelector = { protocol = "tcp", ports = [6443] }
      ingress      = [for subnet in local.api_subnets : { subnet = subnet }]
    })],
  )
}
