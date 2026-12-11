## Why

Images needs an independent cloud folder for its own publishing identity.

## What Changes

Include the standalone Images entity in organization folder provisioning.

## Capabilities

### Modified Capabilities

- `infra-yandex-cloud` also provisions a folder for the Images AppRole.

## Impact

The organization root manages the additional account and its Vault keys.
