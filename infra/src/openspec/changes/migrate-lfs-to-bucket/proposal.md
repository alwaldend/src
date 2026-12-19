## Why

Repository assets currently require Git LFS at checkout and in CI.

## What Changes

Replace current LFS pointers with digest-pinned repository bucket inputs. Disable LFS tracking and require justification for exceptions.

## Capabilities

### New Capabilities

- `bucket-assets` covers retrieval and integrity of repository assets.

## Impact

Build hosts need the read-only mount for these assets. Historical commits retain their original pointers.
