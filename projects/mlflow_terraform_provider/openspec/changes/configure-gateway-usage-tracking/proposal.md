## Why

Gateway operators need to enable request tracing in the same configuration that provisions their endpoint.

## What Changes

- Add a usage tracking setting to the Terraform gateway endpoint.
- Enable it in the checked-in example.

## Capabilities

### New Capabilities

- `gateway-usage-tracking`: Terraform management of endpoint request tracing.

### Modified Capabilities

## Impact

Only the endpoint schema and gateway example change. Newly created endpoints with no explicit setting retain the previous default.
