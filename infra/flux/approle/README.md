---
title: Flux Vault AppRole
---

This Terraform root manages the Flux AppRoles, their DNS and SSH signing
policies, and the Flux PKI, OIDC, and SOPS Transit configuration. Shared Vault
manages the mounts and cross-component memberships, including the Forgejo and
Harbor grants. The [DNS root](../dns/README.md) authenticates with the
`src_infra_flux` AppRole and uses a separate state backend.

Review changes with `//infra/flux/approle:tf.plan`. The
[state transfer record](../openspec/changes/archive/2026-12-26-retain-flux-dns-and-approle/design.md#state-transfer)
describes the completed migration from shared Vault state.

## Operator credentials

The [Operator login role](operator_oidc.tf) binds only
`flux-system/flux-operator-oidc` to the existing OIDC client read policy.
It uses the Kubernetes auth mount configured by cluster setup and issues
five-minute Vault tokens. The certificate signer retains its own role.

Before merging the [External Secrets registration](../sync/external-secrets.yaml),
review `//infra/flux/approle:tf.plan` and apply the new role through
`//infra/flux/approle:tf.apply` with deployment approval. The existing OIDC
client should remain unchanged.
