## Why

Android's host archive expects a separately distributed Cuttlefish CLI.

## What Changes

Pin the Linux x86-64 release from Google's Debian repository and expose
its executable through Bazel.

## Capabilities

### New Capabilities

- `cuttlefish-cli` supplies the upstream client without installing the Debian package.

## Impact

The binary toolchain fetches the approved package on demand. Upgrades
require a new version and integrity check.
