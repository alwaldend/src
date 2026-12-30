## Why

A white terminal can pass the render test because the comparison infers
the screen blend from the exported window itself.

## What Changes

Check that both terminals retain visible text contrast against the
background throughout the sampled frames.

## Capabilities

The desktop demonstration requirements stay unchanged.

## Impact

Only the media render test changes.
