## Why

The default desktop already includes Firefox in the catalog. Developers
need to see the difference between installing a launcher and opening a
window in the running guest.

## What Changes

- Allow connected startup without application templates.
- Provide a guest-bound kubectl target and document the app lifecycle
  with an architecture diagram.

## Capabilities

### Modified Capabilities

- `desktop-apps` gains a way to inspect and populate an empty catalog.

## Impact

The project launcher, deployment code, documentation and tests change.
Existing invocations still start with Firefox available.
