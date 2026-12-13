## Context

The website owns routing in both views. Shared DNS retains mail and verification.

## Goals / Non-Goals

Preserve all answers while moving website bindings to the project.

## Decisions

Delegate the staging zone and maintain its A record with the VM address. Confirm TCP 443 before cutover.

## Risks / Trade-offs

During the previous 300 second TTL, clients may reach Pages. Restore the prior CNAME if the guest cannot serve HTTPS.
