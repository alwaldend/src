# cvd-command Specification

## Purpose

Give repository developers a common command for the pinned Cuttlefish client.

## Requirements

### Requirement: Shared Cuttlefish command

The tools tree SHALL expose the existing Linux x86-64 client as `//tools/cvd`.

#### Scenario: Inspect the client

- **WHEN** a developer runs `bazel run //tools/cvd -- version`
- **THEN** the command reports the same client version as `//projects/graphenebook:cvd`
