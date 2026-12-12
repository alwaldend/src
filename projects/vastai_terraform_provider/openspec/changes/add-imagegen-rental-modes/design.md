## Context

The fixture already serves the actual ComfyUI module through a local Vast.ai endpoint.

## Goals / Non-Goals

Exercise both modes without provisioning infrastructure.

## Decisions

Inspect the outgoing search and change the selected offer during a subsequent plan.

## Risks / Trade-offs

The fixture verifies the request and existing contract, independent of live offer availability.

## Verification

`TestComfyUIModule` in `//projects/vastai_terraform_provider/test/acceptance:acceptance_test`
verified both request orders and rejected an unsupported mode. Changing modes
and returning offer 18 in place of offer 17 produced an empty change plan in
both access modes.
