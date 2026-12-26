## Why

The offline Codex fixture path assumes the monorepo layout and breaks when
the ruleset becomes the module root.

## What Changes

Use the Bazel package name for the test fixture location.

## Capabilities

The existing provider test and evaluation contract are unchanged.

## Impact

Only the offline provider test needs this path.
