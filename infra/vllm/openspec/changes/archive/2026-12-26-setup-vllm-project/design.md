## Context

The Vast.ai project issues a key for each direct rental group member.

## Goals / Non-Goals

Prepare credentials and Terraform state without provisioning compute.

## Decisions

Use the shared issuer and keep the AppRole backend separate from rental state.
The project configuration injects the team key only for the setup label.

## Risks / Trade-offs

The issuer resolves existing identities. Apply the component AppRole before reconciling membership.
