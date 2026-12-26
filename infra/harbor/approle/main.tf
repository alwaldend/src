data "vault_auth_backend" "approle" {
  path = "approle"
}

data "vault_identity_entity" "operator" {
  entity_name = "simeonwarren"
}

data "vault_identity_group" "shared" {
  for_each   = toset(["dev", "approles", "src_infra_flux_cluster"])
  group_name = each.key
}

locals {
  flux_issuer = jsondecode(file("${path.module}/../../../projects/tf_modules/talos_cluster_xcpng/flux.json"))
}

resource "vault_policy" "flux_issuer" {
  name = "src_infra_harbor_flux_issuer"
  policy = jsonencode({
    path = {
      "${local.flux_issuer.mount}/data/${local.flux_issuer.name}" = {
        capabilities = ["read"]
      }
    }
  })
}

module "src_infra_harbor_dns" {
  source  = "../../vault/tf/dns_access"
  name    = "src_infra_harbor"
  secrets = "secrets"
  views   = ["dc1"]
}

module "src_infra_harbor_approle" {
  source = "../../../projects/tf_modules/vault_approle"
  name   = "src_infra_harbor"
  member_entity_ids = [
    data.vault_identity_entity.operator.entity_id,
  ]
  secrets = "secrets"
  policies = [
    module.src_infra_harbor_dns.policy_name,
    module.src_infra_harbor_ssh.policy,
    vault_policy.flux_issuer.name,
  ]
  backend          = data.vault_auth_backend.approle.path
  backend_accessor = data.vault_auth_backend.approle.accessor
}

module "src_infra_harbor_ssh" {
  source          = "../../../projects/tf_modules/vault_ssh_server_role"
  backend         = "ssh/servers"
  name            = "src_infra_harbor_ssh"
  allowed_domains = "harbor.alwaldend.com"
}

module "src_infra_harbor_pki_server" {
  source                   = "../../../projects/tf_modules/vault_pki_server"
  backend                  = "pki/ica_servers"
  name                     = "src_infra_harbor_pki_server"
  allowed_domains          = ["harbor.alwaldend.com"]
  eab_new_member_group_ids = [module.src_infra_harbor_approle.group_id]
  client_flag              = true
  signer_member_group_ids = [
    data.vault_identity_group.shared["src_infra_flux_cluster"].group_id,
  ]
}

module "src_infra_harbor_provider" {
  source      = "../../../projects/tf_modules/vault_oidc_provider"
  name        = "src_infra_harbor_provider"
  issuer_host = var.vault_host
  scopes_supported = [
    "user",
    "groups",
    "email",
  ]
  group_ids = [
    vault_identity_group.src_infra_harbor_users.id,
  ]
  allowed_read_clients_group_ids = [
    vault_identity_group.src_infra_harbor_admins.id,
  ]
  redirect_urls = [
    "${var.harbor_url}/c/oidc/callback",
  ]
}

resource "vault_identity_group" "src_infra_harbor_users" {
  name = "src_infra_harbor_users"
  type = "internal"
  member_group_ids = [
    data.vault_identity_group.shared["dev"].group_id,
    data.vault_identity_group.shared["approles"].group_id,
    vault_identity_group.src_infra_harbor_admins.id,
  ]
  metadata = {
    comment = "Users. Allowed to login with OIDC to Harbor"
  }
}

resource "vault_identity_group" "src_infra_harbor_admins" {
  name = "src_infra_harbor_admins"
  type = "internal"
  member_group_ids = [
    module.src_infra_harbor_approle.group_id,
  ]
  metadata = {
    comment = "Harbor admins"
  }
}

module "src_infra_harbor_cluster_approle" {
  source             = "../../../projects/tf_modules/vault_approle"
  name               = "src_infra_harbor_cluster"
  secret_id_num_uses = 0
  secret_id_ttl      = 31536000
  member_group_ids = [
    vault_identity_group.src_infra_harbor_admins.id,
  ]
  secrets          = "secrets"
  backend          = data.vault_auth_backend.approle.path
  backend_accessor = data.vault_auth_backend.approle.accessor
}

module "src_infra_harbor_cluster_provider" {
  source      = "../../../projects/tf_modules/vault_oidc_provider"
  name        = "src_infra_harbor_cluster_provider"
  issuer_host = var.vault_host
  scopes_supported = [
    "user",
    "groups",
    "email",
  ]
  group_ids = [
    vault_identity_group.src_infra_harbor_users.id,
  ]
  allowed_read_clients_group_ids = [
    vault_identity_group.src_infra_harbor_admins.id,
  ]
  redirect_urls = [
    "https://unused",
  ]
}

resource "vault_identity_group" "src_infra_harbor_cluster_admins" {
  name = "src_infra_harbor_cluster_admins"
  type = "internal"
  member_group_ids = [
    module.src_infra_harbor_cluster_approle.group_id,
  ]
  metadata = {
    comment = "Harbor cluster admins"
  }
}
