# Validation

Core, NAS, development and AL roots pass pinned-provider formatting/validation.
The first packaging check found the development DNS input restricted to its old
core consumer; the grant now names the new development project. All four state
targets and documentation packages build.

The protected serial-197 recovery state was copied, then partitioned using ten
native Terraform state moves through the test-only offline launcher. Conservation
checks cover every original resource, all attributes and provider-private data.
All 800 records remain assigned exactly once: 763 core, 10 NAS, 18 development
and 9 AL. Core lineage is preserved; child states have distinct lineages.
The compact core state is 1,011,701 bytes. The immutable original is unchanged.
No private state content or credential is included in this receipt.

Remote destination states were confirmed empty and core KV metadata version 197
was recorded before migration. All four states were pushed without force and their exact remote address sets
verified. All four live resource plans show no changes. NAS and AL outputs were
saved with zero real resource changes. One AL confirmation was rejected by
automatic approval review for plan visibility; it was canceled, independently
planned and then reapplied with complete visible output. That reconciliation
succeeded. Protected recovery and migration state copies were removed only after
verification. Vault was not restarted or reloaded.

The authorized NAS/cache deployment subsequently completed; the
[coordinated rollout receipt](../../../../../dev/openspec/changes/archive/2026-12-26-mount-runner-cache/deployment.md)
records live storage, mount and real disk-cache-hit acceptance.

Final validation passed all 45 repository/affected tests, semantic lint for
22 targets, documentation packaging, offline Ansible syntax and all five
affected OpenSpec changes. Final comparison and publication identities belong
to the task's Git/delivery receipts.

## MikroTik transfer on 2026-12-13

From revision `e9634df97`, the shared root owned ten MikroTik resources and
the dedicated backend had no Terraform state. The import-only apply adopted
the role, entity, alias, identity group and six policies without modifying
any Vault object. All ten provider IDs matched before core removal. Core KV
version 216 was unchanged at the transfer guard. Removing only those ten
bindings preserved every other core address.

After removing the temporary imports, MikroTik AppRole, accounts and DNS
plans reported no changes. The core plan retained the same three unrelated
Forgejo and TrueNAS group changes as before the transfer. No core apply ran.
Use the migrated source for both roots before resuming other applies.
