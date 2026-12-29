## Why

Image generation clients should use the existing Alwaldend server trust chain.

## What Changes

Use Alwaldend IP certificates for ComfyUI. Install TLS and the hashed login over verified SSH and make clients trust the server issuer.

## Capabilities

### Modified Capabilities

- `imagegen-rental`

## Impact

The rental needs a verified direct SSH endpoint and the component's PKI role. No live changes.
