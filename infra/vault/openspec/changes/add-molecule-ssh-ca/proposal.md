## Why

Allow a Molecule seed ISO to trust a stable public CA key while each smoke
test uses a fresh SSH keypair.

## What Changes

- Declare a dedicated Vault SSH mount and Ed25519 CA.
- Declare a short-lived user signing role scoped to the Fedora smoke guest.
- Provide an exact-path signing policy for the dedicated test AppRole.

## Capabilities

### New Capabilities

- `molecule-ssh-ca`: A dedicated Vault issuer for Molecule smoke certificates.

### Modified Capabilities

None.

## Impact

The issuer and test AppRole share the standalone `infra/vault/ssh_molecule`
Terraform root. The AppRole uses the issuer's signing policy. Bootstrap
access follows membership in the existing `global_admins` group.
