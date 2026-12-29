## Why

The 10.49 GB worker inherited a sample checkpoint, a CUDA toolkit and general development tools from the Vast.ai image. Every fresh rental would have to pull those layers.

## What Changes

Assemble the worker on the shared Ubuntu image used by Llama. Package the application and its GPU runtime explicitly and exclude bundled model weights. Keep the existing profile, authentication and TLS behavior.

## Capabilities

### New Capabilities

### Modified Capabilities

- `imagegen-rental` requires a worker built on the shared Ubuntu base without sample models or development services.

## Impact

The worker build, versioned registry tag, rental configuration and operator instructions change. No Vault changes or rental are required.
