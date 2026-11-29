## Why

The local download host needs a Vault-issued HTTPS certificate for the
dedicated F-Droid hostname.

## What Changes

- Add the exact F-Droid hostname to the download ACME role's allowed names.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `download-identity`: The internal ACME role permits the F-Droid hostname.

## Impact

The standalone download AppRole Terraform root.
