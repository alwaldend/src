## Why

Allow a Molecule seed ISO to trust a stable public CA key while each smoke
test uses a fresh SSH keypair.

## What Changes

- Declare a dedicated Vault SSH mount and Ed25519 CA.
- Declare a short-lived user signing role scoped to the Fedora smoke guest.
- Provide an exact-path signing policy for a future test identity.

## Capabilities

### New Capabilities

- `molecule-ssh-ca`: A dedicated Vault issuer for Molecule smoke certificates.

### Modified Capabilities

None.

## Impact

The issuer lives in the `infra/vault/ssh_molecule` Terraform root with its
own backend state and deployment targets. An authorized deployment and test
identity assignment are prerequisites for using the issuer from Molecule.
