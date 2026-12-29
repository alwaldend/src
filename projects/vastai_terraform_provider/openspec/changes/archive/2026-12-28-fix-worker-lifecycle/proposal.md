## Why

Existing contracts must stay manageable when the marketplace is empty. A single port mapping cannot establish readiness for workers with SSH and HTTPS.

## What Changes

- Support a query for new allocations and bounded discovery of all requested ports while preserving explicit offer IDs and single port waits.

## Capabilities

### Modified Capabilities

- `instance-networking` covers rental planning and port discovery.

## Impact

The change is local to `projects/vastai_terraform_provider` and its callers. Verification is offline.
