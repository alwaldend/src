data "vault_identity_group" "global_admins" {
  group_name = "global_admins"
}

resource "vault_approle_auth_backend_role" "molecule" {
  backend            = "approle"
  role_name          = "src_tools_molecule"
  role_id            = "src_tools_molecule"
  secret_id_num_uses = 1
  secret_id_ttl      = 300
  token_ttl          = 600
  token_max_ttl      = 600
  token_policies     = [vault_policy.ssh_molecule_sign_smoke.name]
}

resource "vault_policy" "bootstrap" {
  name   = "src_tools_molecule_approle"
  policy = <<EOT
    path "auth/${vault_approle_auth_backend_role.molecule.backend}/role/${vault_approle_auth_backend_role.molecule.role_name}/secret-id" {
      capabilities = ["update"]
    }
    path "auth/${vault_approle_auth_backend_role.molecule.backend}/role/${vault_approle_auth_backend_role.molecule.role_name}/secret-id-accessor/destroy" {
      capabilities = ["update"]
    }
EOT
}

resource "vault_identity_group" "operators" {
  name             = "molecule_ssh_operators"
  type             = "internal"
  member_group_ids = [data.vault_identity_group.global_admins.group_id]
  policies         = [vault_policy.bootstrap.name]
}
