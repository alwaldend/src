## Why

XCP-ng imports a separate Image Factory disk even though the repository can assemble Talos with the Xen guest agent.

## What Changes

Use the local NoCloud output for imports and align the imager, CLI and Flux template selection on Talos v1.14.8.

## Capabilities

### New Capabilities

- `talos-template` supplies the locally assembled boot disk to Xen Orchestra.

## Impact

The import host needs the Talos builder prerequisites. Import the versioned template before applying the resource set or provisioning Flux.
