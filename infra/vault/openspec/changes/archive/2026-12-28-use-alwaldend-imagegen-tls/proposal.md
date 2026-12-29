## Why

Image generation clients should use the existing Alwaldend server trust chain.

## What Changes

Grant the image generation deployment role its own short-lived server certificate issuer.

## Capabilities

### New Capabilities

- `imagegen-certificate-issuance`

## Impact

The rental needs a verified direct SSH endpoint and the component's PKI role. No live changes.
