## Context

The static worker serves ComfyUI through Traefik.

## Goals / Non-Goals

Grant the image generation deployment role its own short-lived server certificate issuer. Preserve the static application image and existing CA infrastructure.

## Decisions

Issue a 24-hour IP certificate from the existing server intermediate after network assignment. Only the controller authenticates to Vault. Use strict host-key checking and atomic Traefik updates.

## Risks / Trade-offs

An unverified host prevents delivery. Operators must pin the rental SSH host key and renew certificates on retained rentals.

## Verification

Vault Terraform formatting and offline validation passed. Local review confirmed the exact issue path and read-only mount metadata grant on the deployment identity. Issuance remains untested against a live Vault.
