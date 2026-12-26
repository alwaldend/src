## Context

The source archive removes the owner prefix and rewrites Bazel labels.
The fixture path in YAML kept the prefix.

## Goals / Non-Goals

Keep the same offline test in both layouts without changing live providers.

## Decisions

Pass the package name from BUILD to the existing test environment.
Resolve the fixture under the current workspace in runfiles.

## Risks / Trade-offs

Check the installed SDK against both runfiles layouts to catch path drift.
