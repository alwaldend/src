## Why

GrapheneBook needs FAT tools to build its EFI partition. The pinned
Cuttlefish package already ships them.

## What Changes

Expose the bundled mtools executable to GrapheneBook.

## Capabilities

### Modified Capabilities

- `cuttlefish-cli` exposes the packaged FAT utility.

## Impact

The upstream archive and integrity pin stay the same.
