## Why

GrapheneBook needs a repeatable check of the release's build tools before building Android.

## What Changes

Expose the four host commands from the locked checkout and exercise them in a manual smoke test.

## Capabilities

### New Capabilities

- `soong-bootstrap` builds the host commands for GrapheneBook.

## Impact

Use the existing Repo checkout and Soong launcher. Explicit builds require the Android source download.
