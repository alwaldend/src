## 1. Declare the Molecule SSH issuer

- [x] 1.1 Declare the mount, CA, role, and exact-path policy in a standalone root.
- [x] 1.2 Validate the standalone package and OpenSpec source offline.
- [x] 1.3 Apply the issuer stage. Terraform created the mount, CA, role, and
      policy without changes or deletions. Verify the Ed25519 public endpoint.
- [x] 1.4 Configure, validate, and apply the dedicated Molecule test AppRole
      in its own state. Terraform added the AppRole, exact bootstrap policy,
      and operator group without changes or deletions.
- [x] 1.5 Verify signed SSH access in the smoke, assertion-failure, and
      cancellation scenarios using the deployed test AppRole.

## 2. Consolidate the issuer and AppRole

- [x] 2.1 Move the AppRole declarations into the issuer root and use the
      `global_admins` group as the bootstrap group's member.
- [x] 2.2 Validate the consolidated package offline.
- [x] 2.3 Import the three deployed objects at their existing addresses into
      the issuer backend. Verify the imports, then retire the former state's
      entries with the launcher from `682dfb3024a7b84edf0ff5c654ea49120f87f087`.
- [x] 2.4 Apply the `global_admins` membership change. The reviewed plan and
      apply changed only the operator group in place.
- [x] 2.5 Verify the retired state is empty, the issuer plan has no drift,
      and the live signed smoke test succeeds.

The source state is `tf_backend/approles/src_tools_molecule`. The destination
is `tf_backend/ssh_molecule` in the same Vault deployment namespace. The transfer moved
`vault_approle_auth_backend_role.molecule`, `vault_policy.bootstrap`, and
`vault_identity_group.operators` before the group update. The retired backend
contains no managed objects. Vault's provider reads SSH certificate lifetimes
as numeric strings in seconds, which the configuration now uses directly.
