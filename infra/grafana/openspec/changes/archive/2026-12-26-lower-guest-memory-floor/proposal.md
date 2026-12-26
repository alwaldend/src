## Why

The shared half-size default limits how much RAM the host can reclaim.

## What Changes

Set a 1024 MiB minimum and retain the existing 4096 MiB maximum.

## Capabilities

- Modify `xenorchestra-guest` to require the requested range.

## Impact

Apply the new minimum and retire the temporary VM address mapping.
