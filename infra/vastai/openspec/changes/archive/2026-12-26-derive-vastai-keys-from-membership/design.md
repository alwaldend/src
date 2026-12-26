## Context

The team issuer creates full-access keys. General AppRole membership would
expose them to unrelated consumers.

## Goals / Non-Goals

Preserve the operator, host lookup, seed and rental-test key. Keep GPU
provisioning outside this change. Transfer the existing bindings under the
separate deployment request for PR #293.

## Decisions

The AppRole root resolves declared consumers by name and manages their
group. The team root reads the group and resolves its direct entities. Both
roots use the same module to map names to delivery paths. Preserve exact KV permissions
and limit identity reads to the group and its members. Move existing team
addresses in state and relinquish old administrative bindings without deletion.

## Risks / Trade-offs

Reconcile grants before issuing keys and after removing obsolete deliveries.
Changing Terraform backends requires separately authorized adoption of the
existing identity. Reject plans that recreate it or rotate retained keys.
