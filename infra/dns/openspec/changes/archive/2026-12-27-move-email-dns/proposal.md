## Why

Mail and domain verification have different owners. The linter currently
forces all non-routing apex records into one file.

## What Changes

- Allow separate apex TXT owners while catching conflicting declarations.
- Keep GlobalSign in DNS and transfer mail ownership to Email.

## Capabilities

### Modified Capabilities

- `infra-dns` preserves GlobalSign during the partial state transfer.

## Impact

The two DNS roots require a coordinated transfer before operation.
