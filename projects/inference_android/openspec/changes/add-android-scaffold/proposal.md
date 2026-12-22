## Why

Verify Android packaging and launch independently from native inference.

## What Changes

Build a minimal Material 3 activity with Bazel under the existing application
ID. Include the launcher icon, Android manifest, store metadata and a device
smoke test. Model downloads and inference remain separate.
