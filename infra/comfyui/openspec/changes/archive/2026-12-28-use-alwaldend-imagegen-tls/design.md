## Context

The static worker serves ComfyUI through Traefik.

## Goals / Non-Goals

Use Alwaldend IP certificates for ComfyUI. Install TLS and the hashed login over verified SSH and make clients trust the server issuer. Preserve the static application image and existing CA infrastructure.

## Decisions

Issue a 24-hour IP certificate from the existing server intermediate after network assignment. Only the controller authenticates to Vault. Use strict host-key checking and atomic Traefik updates.

## Risks / Trade-offs

An unverified host prevents delivery. Operators must pin the rental SSH host key and renew certificates on retained rentals.

## Verification

All five mocked Terraform scenarios passed, including incomplete network assignment and certificate delivery. A fixture SSH transport checked strict host verification and private standard input. The packaged Traefik test exercised matching keys, a rejected malformed replacement, authenticated HTTPS, WebSockets and a configuration reload. The client and rental targets use the server intermediate. No live issuance, rental or deployment was attempted.
