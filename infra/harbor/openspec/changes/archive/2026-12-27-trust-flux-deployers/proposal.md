## Why

Harbor needs to recognize the Flux deployer independently of its Vault administrators.

## What Changes

- Use default Flux trust and grant the Harbor setup identity read access to a dedicated public issuer record.

## Capabilities

### New Capabilities

### Modified Capabilities

- `infra-harbor` – Use default Flux trust and grant the Harbor setup identity read access to a dedicated public issuer record.

## Impact

Harbor AppRole and Talos provisioning. Workload authorization and release delivery remain separate.
