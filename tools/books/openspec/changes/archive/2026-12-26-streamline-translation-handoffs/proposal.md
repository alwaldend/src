## Why

The last twenty chapters needed 185 translator execution calls. On 19 chapters
the translator shared a complete draft as partial before submitting it again.
Concurrent corrections also invalidated thirteen reviewer checkpoints.

## What Changes

- Combine local draft updates, automatic handoff, outstanding correction context
  and a bounded range of source text with relevant terminology in one call.
- Let the reviewer reconcile concurrent edits from the exact prefix shown.
- Update the book workflow and skill while retaining manual operations.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `markdown-books` gains a sequential chunk workflow with independent review.

## Impact

The book CLI, local translation workspace, tests and instructions change.
Published editions, the manifest format and publication gates stay unchanged.
