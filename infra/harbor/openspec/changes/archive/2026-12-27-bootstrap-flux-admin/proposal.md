## Why

Harbor has its own cluster and trusts one platform-controlled deployment identity.

## What Changes

Enable the Talos module's admin binding for the Harbor deployer alongside Vault administration.

## Capabilities

### Modified Capabilities

- `infra-harbor` covers destination administrator access.

## Impact

The identity can deploy cluster-wide. Changes to charts using it require the same review as cluster administration.
