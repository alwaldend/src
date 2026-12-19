## Why

The repository bucket AppRole root needs the existing Vault backend configuration.

## What Changes

- Register the AppRole package in the Bazel visibility group for standalone roots.

## Impact

Only build visibility changes. Vault policies and shared memberships stay unchanged.
