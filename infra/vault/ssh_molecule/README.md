---
title: Molecule SSH issuer
description: Standalone Terraform stage for the Molecule SSH certificate authority
---

This Terraform root owns the `ssh/molecule` mount, Ed25519 issuer, and test
AppRole. It uses one state and a single set of deployment targets under
`//infra/vault/ssh_molecule`.

The `smoke` role signs Ed25519 keys for the `fedora` user principal. Its
default certificate lifetime is 15 minutes, and callers can request up to
one hour. The `ssh_molecule_sign_smoke` policy permits signing through this
role. [The test AppRole](approle.tf) assigns that policy to `src_tools_molecule`
and grants `global_admins` access to bootstrap it.

The already-deployed AppRole resources require a [state transfer](../openspec/changes/add-molecule-ssh-ca/tasks.md#2-consolidate-the-issuer-and-approle)
before applying this configuration.

After deployment, the seed ISO can use the CA public key from
`ssh/molecule/public_key` as its build input. The test generates its own keypair
and sends the public key to `ssh/molecule/sign/smoke` at runtime.

Offline validation uses `//infra/vault/ssh_molecule:tf_tests.validate_test`.
The stage has its own `:tf.plan` and `:tf.apply` targets.
