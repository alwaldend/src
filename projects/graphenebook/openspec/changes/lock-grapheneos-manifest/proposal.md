## Why

GrapheneBook needs a reviewable source selection independent of the fetch date.

## What Changes

Reference the pinned GrapheneOS submanifest in native Repo XML and check in its generated lock.

## Capabilities

### New Capabilities

- `source-lock` fixes GrapheneBook project revisions.

## Impact

Repo fetches the manifest repository by commit. Image builds remain out of scope.
