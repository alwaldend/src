## Why

- Release aggregation breaks wildcard build analysis
- An unterminated section silently truncates a file
- Standalone rules archives retain monorepo-only dependencies
- A failed relay refresh can replace a valid inventory
- The Python installer loses file modes and risks partial replacement
- Invoking the root formatter from a package can silently narrow its work
- Restore generation, formatting and checkout scan checks

- Make interrupted CI checkout initialization recoverable.

## What Changes

- List the twelve participating release heads explicitly.
- Reject unmatched section markers before replacing a file.
- Relocate standalone BUILD metadata and declare the packaged CLI dependencies.
- Validate a staged relay download before replacing the inventory.
- Preserve archive entry modes and publish complete copies.
- Resolve repository formatter inputs from the workspace root.
- Reconcile Gazelle and Buildifier output and scope the scanner exception to the pinned model revision.
- Publish a CI checkout after its ownership marker is present.

## Impact

Validate the affected entry points in infra/src with local checks.
