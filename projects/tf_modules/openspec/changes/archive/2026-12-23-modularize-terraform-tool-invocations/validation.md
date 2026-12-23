# Verification

The source inventory found nine provisioners and three executable external data
sources. All twelve calls are now declared by eight operation-specific modules.

Bazel passed formatting for all six roots, offline validation for XCP-ng, the
MLOps GitLab root, and the website VM root, the Forgejo runner and signing-key
acceptance tests, the push mirror and Xen Orchestra tool tests, OpenSpec validation, offline skill
evaluation configuration validation, and repository quality tests. Semantic
lint also built the affected wrappers and the canonical skill.

The runner fixture applied its existing address, loaded the actual consumer
and its moved block, and reapplied with a disabled executable. The signing
fixture verified creation, repeat apply, explicit replacement, and exclusion of
private values from state. A disposable Terraform mirror fixture moved an
existing instance with zero additions, changes, or destroys, then removed the
catalog entry and observed one destroy-time invocation.

## Live reconciliation on 2026-12-05

- XCP-ng moved AppRole storage and runner-cache state. The updated packaged
  executable hash triggered one replacement of the Terraform OIDC bootstrap
  record and reran its reconciliation command.
- Forgejo setup moved both signing bootstrap records with zero adds, updates,
  or deletes. The mirrors root moved three mirror records with the same counts.
- The website root replaced its Terraform VM bootstrap record to record the
  VDI ID alongside the existing image digest. The helper reconciled the
  existing VM and returned its boot and persistent disk IDs.
- The full Forgejo service plan hit existing deletion guards. A targeted
  migration of the runner registration included its old and new addresses
  and completed with zero adds, updates, or deletes. The follow-up full plan
  still attempts to delete the protected checkout mirror and runner account.
  Keep the runner move until the full service root passes verification.
- The MLOps GitLab provider timed out during the TLS handshake before
  producing a plan. An unauthenticated HTTPS probe also timed out.
  Keep the GitLab move until a successful apply and verification.

Follow-up full plans for XCP-ng, Forgejo setup, Forgejo mirrors, and the website
VM reported no changes with their completed move blocks removed.
