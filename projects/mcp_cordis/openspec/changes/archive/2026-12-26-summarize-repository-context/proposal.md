## Why

Repeated context lookups resend policies the caller already has. A path lookup also requires a separate search for the nearest README and OpenSpec workspace.

## What Changes

Return bounded document pointers and support policy reuse by path and digest. Explain the specific Git LFS status failure caused by a read-only temporary directory at the point where it is reported.

## Capabilities

### New Capabilities

### Modified Capabilities

- `project-mcp-cordis` exposes reusable repository context.

## Impact

The existing `repo_context_get` response gains fields. Existing callers retain the default instruction bodies.
