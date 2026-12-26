## Context

The Vault issuer and OAuth callback use the Operator hostname. A DNS
alias keeps this name in the TLS request and application URL.

## Goals / Non-Goals

Keep DC1 traffic local. Preserve public authentication and Vault login.

## Decisions

Keep the global record key. Move the RouterOS binding to the new DC1
key so Terraform can change the CNAME target on the existing record.

## Risks / Trade-offs

DC1 browsers need the Vault server CA. Verify internal TLS before DNS cutover.
