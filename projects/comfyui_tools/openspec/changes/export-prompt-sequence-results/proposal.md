## Why

Prompt sequences need a readable run overview and a portable record of the
images and settings that produced them.

## What Changes

- Publish a numbered vertical PNG and a ZIP for still-image prompt sequences.
- Offer distinct text-to-image, shared-source, multi-reference and chained
  image-to-image sequence Apps.

## Capabilities

### New Capabilities

- `prompt-sequence-exports`: Ordered sequence previews and reproducible exports.

### Modified Capabilities

None.

## Impact

The shared workflow builder and the first-party Prompt Sequence module change.
The pinned App Mode renderer supports native image and file outputs. The ZIP
can also carry an HTML overview for offline browsing after extraction.
