## Why

The last translation batch involved 56 translator searches, eight metadata resubmissions, hundreds of repeated speaker alerts, a repeated 125-block review after compaction and workers waiting beyond final sampling.

## What Changes

Show relevant historical renderings at the point of translation. Keep localized author credits, focus speaker diagnostics on ambiguity, support safe checkpoint recovery and let workers finish on the last verified sample.

## Capabilities

### New Capabilities

### Modified Capabilities

- `markdown-books` supports more efficient sequential translation and recovery.

## Impact

The book CLI, its local handoff workspace and the book skill change. Existing publications, review authority and the bucket format stay compatible.
