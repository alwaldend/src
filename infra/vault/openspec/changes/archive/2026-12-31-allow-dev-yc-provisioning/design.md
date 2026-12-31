## Context

The org1 folder module already maps the development entity to a folder account.

## Goals / Non-Goals

Let the provisioning wrapper fetch its IAM key. Keep account creation and rotation
with the org1 owner.

## Decisions

Attach an exact KV read to the existing role. The optional module policy would
also grant reads of other keys and metadata listing.

## Risks / Trade-offs

The key administers the dev folder. The builder's Terraform commands and YC
diagnostic runner select the injector. Keep the grant until teardown is complete.
