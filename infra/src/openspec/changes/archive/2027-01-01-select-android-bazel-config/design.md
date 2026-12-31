## Context

The Android toolchain label belongs to this root module. Nested modules
also read the shared Bazel settings.

## Goals / Non-Goals

Allow a host or a single invocation to enable the NDK. Leave the SDK
registration with the Android rules.

## Decisions

Define the build flag under `al_android` in the root rc. Hosts supply
paths under the same name so the configuration exists outside this workspace.

## Risks / Trade-offs

The managed accounts require local SDK paths. Test the bootstrap,
both profiles and the standalone workspace before rollout.
