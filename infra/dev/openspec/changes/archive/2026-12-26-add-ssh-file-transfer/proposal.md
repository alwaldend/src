## Why

Developers need a Bazel entry point for transferring files to dev1 using a short-lived SSH certificate.

## What Changes

- Add SCP and rsync targets for dev1 with strict host-key verification.

## Capabilities

### New Capabilities

- `dev1-file-transfer` provides certificate-authenticated file transfers to dev1.

### Modified Capabilities

## Impact

The targets use the existing development AppRole and pinned workstation host key.
