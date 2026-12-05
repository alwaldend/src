data "vault_generic_secret" "oidc_client" {
  path = "identity/oidc/client/src_infra_xcp_ng_provider"
}

data "xenorchestra_pools" "all" {
}

locals {
  oidc_authorization = {
    admin_group = "src_infra_xcp_ng_admins"
    user_group  = "src_infra_xcp_ng_users"
  }
  oidc_configuration = {
    discoveryURL = "https://vault.alwaldend.com:8200/v1/identity/oidc/provider/src_infra_xcp_ng_provider/.well-known/openid-configuration"
    clientID     = data.vault_generic_secret.oidc_client.data.client_id
    clientSecret = data.vault_generic_secret.oidc_client.data.client_secret
    advanced = {
      callbackURL   = "${trimsuffix(replace(var.xoa_url, "wss://", "https://"), "/")}/signin/oidc/callback"
      usernameField = "username"
      scope         = "user groups"
    }
  }
}

module "oidc" {
  source = "../../../projects/tf_modules/xenorchestra_oidc"

  url           = var.xoa_url
  insecure      = var.xoa_insecure
  discovery_url = local.oidc_configuration.discoveryURL
  admin_group   = local.oidc_authorization.admin_group
  configuration = jsonencode(local.oidc_configuration)
  authorization = jsonencode(local.oidc_authorization)
}
