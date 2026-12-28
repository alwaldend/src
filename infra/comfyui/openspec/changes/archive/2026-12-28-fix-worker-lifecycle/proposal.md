## Why

A paid worker can lose HTTPS if renewal needs another offer or SSH is still being mapped. Duplicated port settings and discarded daemon failures also make startup unreliable.

## What Changes

- Plan capacity only for allocation, wait for both ports and preserve the cause of an SSH failure. Resolve the backend port and profile arguments together.

## Capabilities

### Modified Capabilities

- `imagegen-rental` covers worker readiness and renewal.

## Impact

The change is local to `infra/image_gen` and its callers. Verification is offline.
