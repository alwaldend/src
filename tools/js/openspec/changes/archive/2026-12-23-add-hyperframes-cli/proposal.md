## Why

Provide a reproducible HyperFrames CLI for authoring and rendering HTML video
compositions from the repository.

## What Changes

- Pin the published HyperFrames CLI in the repository tools workspace.
- Expose its executable through Bazel and document local rendering prerequisites.
- Register one repository skill, `repo-hyperframes`, and materialize the matching
  upstream release on demand.

## Capabilities

This developer tooling change uses `skip_specs: true`.

## Impact

The existing tools pnpm workspace owns the dependency pin and lock. Bazel uses
its existing Node toolchain and package store.
