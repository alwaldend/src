module "src_infra_dc1_forgejo1_approle" {
  source = "../../../projects/tf_modules/vault_approle"
  name   = "src_infra_dc1_forgejo1"
  member_entity_ids = [
    vault_identity_entity.simeonwarren.id,
  ]
  secrets = vault_mount.secrets.path
  policies = [
    module.dns_access["src_infra_dc1_forgejo1"].policy_name,
    module.src_infra_dc1_forgejo1_ssh.policy,
  ]
  backend          = vault_auth_backend.approle.path
  backend_accessor = vault_auth_backend.approle.accessor
}

module "src_infra_dc1_forgejo1_ssh" {
  source          = "../../../projects/tf_modules/vault_ssh_server_role"
  backend         = vault_mount.ssh_servers.path
  name            = "src_infra_dc1_forgejo1_ssh"
  allowed_domains = "forgejo.alwaldend.com"
}

module "src_infra_dc1_forgejo_pki_server" {
  source                   = "../../../projects/tf_modules/vault_pki_server"
  backend                  = module.pki_ica_servers.backend
  name                     = "src_infra_dc1_forgejo1_pki_server"
  allowed_domains          = ["git.alwaldend.com", "forgejo.alwaldend.com"]
  eab_new_member_group_ids = [module.src_infra_dc1_forgejo1_approle.group_id]
  client_flag              = true
}

module "src_infra_dc1_forgejo1_provider" {
  source      = "../../../projects/tf_modules/vault_oidc_provider"
  name        = "src_infra_dc1_forgejo1_provider"
  issuer_host = var.vault_host
  scopes_supported = [
    vault_identity_oidc_scope.user.name,
    vault_identity_oidc_scope.groups.name,
    vault_identity_oidc_scope.ssh.name,
    vault_identity_oidc_scope.email.name,
  ]
  group_ids = [
    vault_identity_group.src_infra_dc1_forgejo1_users.id,
  ]
  allowed_read_clients_group_ids = [
    module.src_infra_dc1_forgejo1_approle.group_id,
  ]
  redirect_urls = [
    "${var.forgejo_url}/user/oauth2/vault/callback",
  ]
}

resource "vault_identity_group" "src_infra_dc1_forgejo1_users" {
  name              = "src_infra_dc1_forgejo1_users"
  type              = "internal"
  member_entity_ids = [data.vault_identity_entity.standalone_approles["src_infra_images"].entity_id]
  member_group_ids = [
    vault_identity_group.dev.id,
    vault_identity_group.approles.id,
    vault_identity_group.src_infra_dc1_forgejo1_admins.id,
  ]
  metadata = {
    comment = "Users. Allowed to login with OIDC to Forgejo"
  }
}

resource "vault_identity_group" "src_infra_dc1_forgejo1_restricted" {
  name              = "src_infra_dc1_forgejo1_restricted"
  type              = "internal"
  member_entity_ids = []
  member_group_ids  = []
  metadata = {
    comment = "Restricted forgejo users"
  }
}

resource "vault_identity_group" "src_infra_dc1_forgejo1_admins" {
  name              = "src_infra_dc1_forgejo1_admins"
  type              = "internal"
  member_entity_ids = []
  member_group_ids = [
    module.src_infra_dc1_forgejo1_approle.group_id,
  ]
  metadata = {
    comment = "Forgejo admins"
  }
}

resource "vault_identity_group" "src_infra_dc1_forgejo1_package_writers" {
  name = "src_infra_dc1_forgejo1_package_writers"
  type = "internal"
  member_entity_ids = [
    module.src_third_party_approle.entity_id,
    data.vault_identity_entity.standalone_approles["src_infra_images"].entity_id,
  ]
  metadata = {
    comment = "Forgejo organization package writers"
  }
}

resource "vault_identity_group" "src_infra_dc1_forgejo1_src_writers" {
  name              = "src_infra_dc1_forgejo1_src_writers"
  type              = "internal"
  member_entity_ids = [data.vault_identity_entity.standalone_approles["src_infra_flux_git"].entity_id]
  metadata = {
    comment = "Forgejo src repository automation writer"
  }
}
