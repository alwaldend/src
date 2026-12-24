terraform {
  required_providers {
    vault = {
      source  = "hashicorp/vault"
      version = "5.8.0"
    }
  }
}

data "vault_auth_backend" "approle" {
  path = "approle"
}

data "vault_identity_group" "operators" {
  group_name = "global_admins"
}

module "dns" {
  source  = "../../vault/tf/dns_access"
  name    = "src_infra_ingress"
  secrets = "secrets"
  views   = ["dc1", "global"]
}

module "approle" {
  source = "../../../projects/tf_modules/vault_approle"
  name   = "src_infra_ingress"
  member_group_ids = [
    data.vault_identity_group.operators.group_id,
  ]
  policies = [
    module.dns.policy_name,
    module.ssh.policy,
  ]
  secrets          = "secrets"
  backend          = data.vault_auth_backend.approle.path
  backend_accessor = data.vault_auth_backend.approle.accessor
}

module "ssh" {
  source          = "../../../projects/tf_modules/vault_ssh_server_role"
  backend         = "ssh/servers"
  name            = "src_infra_ingress_ssh"
  allowed_domains = "ingress.alwaldend.com"
}

module "pki_server" {
  source  = "../../../projects/tf_modules/vault_pki_server"
  name    = "src_infra_ingress_dc1_pki_server"
  backend = "pki/ica_servers"
  allowed_domains = [
    jsondecode(file("${path.module}/../dns/dnsconfig.json")).records.host1_dc1.A.name,
    jsondecode(file("${path.module}/../../flux/dns/dnsconfig.json")).records.operator.CNAME.name,
    jsondecode(file("${path.module}/../../nas/dns/dnsconfig.json")).records.cloud_root_global.CNAME.name,
  ]
  allow_subdomains         = false
  client_flag              = false
  eab_new_member_group_ids = [module.approle.group_id]
}
