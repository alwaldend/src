## Context

The pinned driver launches Soong immediately after building its host commands.

## Goals / Non-Goals

Compile the host commands without starting Blueprint or selecting a device.

## Decisions

Declare the command names and Go packages in GrapheneBook. Call the checkout's
Microfactory functions using the existing Soong action and its private PATH.
Select bootstrap inputs in the checkout's BUILD overlay.

## Risks / Trade-offs

The full checkout is large. Mark the build and smoke test manual and verify
the source paths and command list when updating the lock.
