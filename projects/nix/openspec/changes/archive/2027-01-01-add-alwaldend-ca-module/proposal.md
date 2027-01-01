## Why

The live system has the NixOS public trust store, but it cannot verify
the Alwaldend CA. Other NixOS configurations need the same trust without
importing a laptop module.

## What Changes

- Export a reusable NixOS module for the Alwaldend server CA chain.
- Import the module in the Zenbook live image.
- Check the flake's certificate copy against the public PKI snapshot.

## Capabilities

### New Capabilities

- `alwaldend-ca` adds the repository CA chain to system trust.

## Impact

The Nix flake and its live image change. No host configuration, private
key or issuer changes are required.
