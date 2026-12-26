## Why

A blind objection sent in chat can wait behind a blocking CLI read. An incomplete batch can pass validation for a shorter prefix. Tool call counts also obscure time spent compacting context.

## What Changes

- Route revision-specific objections to the independent reviewer and let sampling continue.
- **BREAKING** Make batch publication require exact bounds and preflight all selected entries. Keep single revisions and safe retries.
- Measure handoff latency and recorded compaction time. Keep continuity bounded in fresh reader contexts.

## Capabilities

### New Capabilities

### Modified Capabilities

- `markdown-books` gains durable objections, exact release checks and timing evidence.

## Impact

The book CLI, local review records, documentation and repo-book skill change. The bucket layout and stored chapters remain unchanged.
