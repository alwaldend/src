## Why

- Removing an unregistered Cordis package can delete source
- Concurrency can drop a Cordis registration

## What Changes

- Preserve files when a package registration is absent.
- Exclude concurrent project mutations and detect intervening configuration edits.

## Impact

Validate the affected entry points in projects/mcp_cordis with local checks.
