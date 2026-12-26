## Why

The Talos module currently sets equal RAM bounds on every VM. Flux needs
to request a lower bound independently of its maximum.

## What Changes

Accept an optional per-node `memory_min_gib` and preserve fixed RAM when
the caller omits it.

## Capabilities

### Modified Capabilities

- `project-tf-modules` allows per-node dynamic memory ranges.

## Impact

Only callers setting a lower minimum request ballooning. Guest support
and sizing remain deployment concerns.
