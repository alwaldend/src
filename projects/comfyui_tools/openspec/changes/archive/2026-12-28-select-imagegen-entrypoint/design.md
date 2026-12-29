## Context

The evaluator passes the same profile to the same worker as Terraform.

## Goals / Non-Goals

Preserve the public installation fingerprint and exclude credentials from launch parameters.

## Decisions

Render only Docker options. Extend the existing private installer input to carry the gated credential.

## Risks / Trade-offs

Test both public and gated launch inputs and refusal to start without required credentials.
