terraform {
  required_providers {
    vault = {
      source  = "hashicorp/vault"
      version = "5.8.0"
    }
  }
}

provider "vault" {}

locals {
  molecule_ssh_default_ttl_seconds = 15 * 60
  molecule_ssh_max_ttl_seconds     = 60 * 60
}

resource "vault_mount" "ssh_molecule" {
  path                      = "ssh/molecule"
  type                      = "ssh"
  description               = "SSH user certificates for disposable Molecule guests"
  default_lease_ttl_seconds = local.molecule_ssh_default_ttl_seconds
  max_lease_ttl_seconds     = local.molecule_ssh_max_ttl_seconds
}

resource "vault_ssh_secret_backend_ca" "molecule" {
  backend              = vault_mount.ssh_molecule.path
  generate_signing_key = true
  key_type             = "ed25519"
}

resource "vault_ssh_secret_backend_role" "molecule_smoke" {
  backend                 = vault_ssh_secret_backend_ca.molecule.backend
  name                    = "smoke"
  key_type                = "ca"
  allow_user_certificates = true
  allow_host_certificates = false
  allow_empty_principals  = false
  default_user            = "fedora"
  allowed_users           = "fedora"
  ttl                     = tostring(local.molecule_ssh_default_ttl_seconds)
  max_ttl                 = tostring(local.molecule_ssh_max_ttl_seconds)

  allowed_user_key_config {
    type    = "ed25519"
    lengths = [0]
  }
}

resource "vault_policy" "ssh_molecule_sign_smoke" {
  name   = "ssh_molecule_sign_smoke"
  policy = <<EOT
    path "${vault_mount.ssh_molecule.path}/sign/${vault_ssh_secret_backend_role.molecule_smoke.name}" {
      capabilities = ["update"]
    }
EOT
}
