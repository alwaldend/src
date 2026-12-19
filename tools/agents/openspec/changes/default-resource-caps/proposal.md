## Why

An omitted capacity limit can let a resource grow beyond its intended use.
The repository bucket exposed a gap in the infrastructure guidance.

## What Changes

Set supported resource caps by default and document justified exceptions.

## Capabilities

### New Capabilities

- `resource-caps` covers sizing and reviewing infrastructure limits.

## Impact

This changes the repo-infra skill and its evaluation. It does not resize
existing resources or authorize deployment.
