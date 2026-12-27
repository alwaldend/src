## Context

The Cuttlefish archive contains a multicall mtools binary.

## Goals / Non-Goals

Make it available to the image builder without installing host software.

## Decisions

Use the same toolchain and executable naming convention as the launch helpers.

## Risks / Trade-offs

The executable dispatches by name. Exercise its format and copy commands
through the consuming ESP target.
