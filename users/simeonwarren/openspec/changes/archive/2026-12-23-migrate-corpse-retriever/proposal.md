## Why

The original Chinese Markdown edition of _Corpse Retriever_ predates the
repository's SRI layout. The current reader cannot resolve the old keys.

## What Changes

- Move the 812 entries in reading order, including author notes, to the
  versioned chapter directories and pin their original bytes for Bazel.
- Verify every replacement before removing the corresponding legacy keys.

## Capabilities

This data migration uses the existing storage contract.

## Impact

The book package supplies Markdown, a manifest and an EPUB. The manuscript
stays in private storage and the public catalog retains its existing covers.
