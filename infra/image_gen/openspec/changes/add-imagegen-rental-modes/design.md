## Context

The deployment selects hardware separately from the rental lifetime.

## Goals / Non-Goals

The deployment keeps its hardware profiles, access controls and spending limits. This change introduces no time or traffic estimates.

## Decisions

Pass the Terraform input to the ComfyUI module. The evaluator reads the same environment variable.

## Risks / Trade-offs

A mode applies only to the selection of new capacity. Users can unset it after a long run.
