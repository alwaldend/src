## Why

The existing Traefik mirror is behind the version pinned for the repository binary.

## What Changes

Pin the official v3.8.3 image index, publish that version to Forgejo and expose the existing inventory to the Flux sync test.

## Impact

Only the Traefik image changes. The standard publication contract is unchanged.
