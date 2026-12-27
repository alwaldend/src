## Context

The verified package already contains the required executables.

## Goals / Non-Goals

Make individual helpers available to Bazel. Leave session setup to the caller.

## Decisions

Use the existing binary toolchain and preserve upstream executable names.

## Risks / Trade-offs

Check helper names and launch behavior when updating Cuttlefish.
