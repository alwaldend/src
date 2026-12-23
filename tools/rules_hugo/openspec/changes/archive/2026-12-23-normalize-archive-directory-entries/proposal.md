## Why

The pinned Go runtime rejects a missing directory passed to `os.Root.MkdirAll`
with the trailing slash from a standard tar directory header. The site
worker stops before Hugo reads the archive.

## What Changes

- Strip the trailing directory separator before creating an archive directory.
- Preserve root-scoped extraction and existing file and symlink handling.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.
