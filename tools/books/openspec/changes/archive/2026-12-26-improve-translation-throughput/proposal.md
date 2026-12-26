## Why

The last translation run spent extra turns waiting for reviewed revisions, looking up terms and repeating accepted diagnostics. Batch timing obscured changes in drafting speed.

## What Changes

- Allow ordered approval with independent reading of subsequent drafts.
- Return more relevant terminology, report new validation information once and measure per-range drafting separately from concurrent work.
- Align the book skill and CLI workflow with these behaviors.

## Capabilities

### Modified Capabilities

- `markdown-books` gains translation handoffs and timing for independent workers.

## Impact

The local book command, tests and instructions change. Published file formats and approval requirements remain unchanged.
