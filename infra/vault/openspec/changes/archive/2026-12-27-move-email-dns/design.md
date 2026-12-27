## Context

The Vault administrative backend and DNS policy module restrict their
Bazel consumers.

## Decisions

Grant the Email AppRole package the same build visibility as other
standalone identities. Keep shared Vault memberships unchanged.

## Risks / Trade-offs

Check the generated role configuration and validate its provider schema
offline. Live provisioning requires separate authorization.
