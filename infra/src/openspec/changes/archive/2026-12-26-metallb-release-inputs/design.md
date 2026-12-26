## Context

The host port wrapper was the only consumer of the custom Traefik downloader.

## Goals / Non-Goals

Keep the existing Forgejo mirrors and avoid adding new dependency pins.

## Decisions

Use the same direct Helm release pattern as cert-manager. Grant the Flux
workload package access to the existing inventories and L2 values.

## Risks / Trade-offs

The installer needs the two published archives. Verify the pinned
archives and the actual rendered images before handoff.
