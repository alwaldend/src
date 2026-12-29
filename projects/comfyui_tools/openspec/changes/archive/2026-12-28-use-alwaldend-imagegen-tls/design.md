## Context

The static worker serves ComfyUI through Traefik.

## Goals / Non-Goals

Deliver Alwaldend TLS credentials for evaluation workers and update operator guidance. Preserve the static application image and existing CA infrastructure.

## Decisions

Issue a 24-hour IP certificate from the existing server intermediate after network assignment. Only the controller authenticates to Vault. Use strict host-key checking and atomic Traefik updates.

## Risks / Trade-offs

An unverified host prevents delivery. Operators must pin the rental SSH host key and renew certificates on retained rentals.

## Verification

The offline controller exercised simulated Vault issuance, delivery to the assigned SSH port, masked failure diagnostics, cleanup and retained rentals. The startup and skill tests passed. No live credentials or provider operations were used.
