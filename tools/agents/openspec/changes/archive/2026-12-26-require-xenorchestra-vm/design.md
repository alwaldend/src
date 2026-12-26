## Context

General module guidance leaves the VM boundary optional.

## Goals / Non-Goals

Make use mandatory in Terraform. Leave concrete defaults in the module.

## Decisions

Link the module from the skill and describe adoption in the Terraform reference.
Use a Promptfoo case covering a VM without confirmed balloon support.

## Risks / Trade-offs

Moving existing resources without address mappings risks disk loss. Require
state-preserving moves and review before any separately authorized deployment.
