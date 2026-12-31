## Why

Backports often need a few upstream files from a different revision. Copying
a whole kernel or embedding large patches would duplicate upstream code.

## What Changes

Allow a Repo consumer to add or replace selected files in a locked project
from a pinned source before applying local patches.

## Capabilities

### Modified Capabilities

- `manifest-checkout` supports integrity-checked file overlays.

## Impact

Only declarations using overlays fetch additional files.
