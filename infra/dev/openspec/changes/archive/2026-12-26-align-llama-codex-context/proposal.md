## Why

Codex uses fallback context metadata for AtomicChat and can reach the
server limit before it compacts the conversation.

## What Changes

Use the rental's reported context window and compact at 85 percent of it.
Allow 20 minutes between stream events on this provider while llama.cpp
processes a large compaction request.
