## Context

The Llama entrypoint already supervises OpenSSH for the lifetime of the rental.

## Goals / Non-Goals

Preserve the Llama boot protocol and isolate runtime code from provider credentials.

## Decisions

Place common process management and packages under the Images owner. Each worker supplies its own loopback port.

## Risks / Trade-offs

Test both account key rejection and SSH access on loopback. No Llama rollout is required.
