## Why

ComfyUI users need reusable pose references for workflows that accept an
OpenPose skeleton. OpenPoses supplies a rendered skeleton and editable joint
coordinates for each pose.

## What Changes

- Expose the paired PNG and JSON files from the pinned OpenPoses v2.0 archive.
- Document how to locate the extracted files for use in ComfyUI.

## Capabilities

### New Capabilities

- `openposes-collection` provides the paired skeleton images and joint data.

### Modified Capabilities

## Impact

A third-party Bazel package owns the archive pin. The ComfyUI tools guide
directs users to the collection.
