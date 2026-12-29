## Context

Controller startup can precede a rental by more than ten minutes. The worker IP is available only after creation.

## Goals / Non-Goals

Check authorization immediately before allocation and keep transient credentials out of reports. Preserve cleanup and reuse behavior.

## Decisions

Close the team key lookup session before running the matrix. Use AL for a capability check before creating a contract and again to issue the IP certificate. Generate a random temporary password for the CLI and deliver its bcrypt verifier over SSH. Reuse installs a new login.

## Risks / Trade-offs

Authentication must still work when the IP arrives. The existing cleanup policy covers failures after creation.
