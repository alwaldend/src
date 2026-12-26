## Decisions

Resolve the repository bucket identity alongside Images and union the names
with existing members. This preserves module keys and avoids the unrelated
PKI and child-token privileges of the general AppRole group.

## Risks / Trade-offs

Create the standalone identity first so the organization lookup succeeds.
