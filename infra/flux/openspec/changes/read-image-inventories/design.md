## Context

The Flux workload configuration consumes four sets of OCI image pins.

## Goals / Non-Goals

Read the image pins from Images and the Helm versions from third_party.
Keep upstream versions, digests and registry paths unchanged.

## Decisions

Package the JSON inputs with the existing Terraform root and keep the
controller and release selections intact.

## Risks / Trade-offs

Verify packaged input paths before any deployment.
