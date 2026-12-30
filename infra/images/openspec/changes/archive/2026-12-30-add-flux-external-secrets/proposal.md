## Why

The External Secrets deployment needs its controller image on Forgejo.

## What Changes

Use the existing OCI publication mechanism for the official External Secrets index.

## Impact

Publish only the approved v3.0.0 index and verify all platform entries.
