## Context

The pinned driver launches Soong immediately after building its host commands.

## Goals / Non-Goals

Compile the host commands without starting Blueprint or selecting a device.

## Decisions

Declare the command names and Go packages in GrapheneBook. Call the checkout's
Microfactory functions using the existing Soong action and its private PATH.
Track the verified checkout through its lock and let Android find the bootstrap inputs.

## Risks / Trade-offs

The full checkout is large. Mark the build and smoke test manual and verify
the source paths and command list when updating the lock.

## Blueprint

The release driver asks Ninja to run the primary builder after building it.
Use the same Blueprint bootstrap API with no primary builder invocations
and request the executable directly from Ninja. This keeps product setup
out of the host build. Use the Android Go workspace to compile the small
adapter against the same source revision. Changes to Blueprint or the Go
workspace may require updating it when the lock changes.
