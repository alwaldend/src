---
title: Molecule SSH issuer
description: Standalone Terraform stage for the Molecule SSH certificate authority
---

This Terraform root owns the `ssh/molecule` mount and Ed25519 issuer. It uses
its own state and deployment targets under `//infra/vault/ssh_molecule`.

The `smoke` role signs Ed25519 keys for the `fedora` user principal. Its
default certificate lifetime is 15 minutes, and callers can request up to
one hour. The `ssh_molecule_sign_smoke` policy permits signing through this
role and awaits assignment to the test identity.

After deployment, the seed ISO can use the CA public key from
`ssh/molecule/public_key` as its build input. The test generates its own keypair
and sends the public key to `ssh/molecule/sign/smoke` at runtime.

Offline validation uses `//infra/vault/ssh_molecule:tf_tests.validate_test`.
The stage has its own `:tf.plan` and `:tf.apply` targets.
