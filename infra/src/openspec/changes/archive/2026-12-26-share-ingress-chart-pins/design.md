## Context

The modules use the same release metadata as the chart mirrors.

## Goals / Non-Goals

Preserve a single source for the mirrored artifacts.

## Decisions

Expose each chart inventory only to its corresponding module. Include
MetalLB's layer 2 values with its chart metadata.

## Risks / Trade-offs

Verify both Terraform test inputs and packaged runtime files after the
visibility change.
