## Why

Exercise the public Nanos deployment on the existing staging hostname before considering production.

## What Changes

Build a staging guest and separate ACME volume and switch staging DNS after boot verification.

## Capabilities

### New Capabilities

- `staging-nanos`: HTTPS staging on Yandex Cloud.

## Impact

Website packaging, private image publication, website compute and staging DNS. Production stays on Download.

The project also takes ownership of production and staging routing and retires
the unused Pages DNS name. Mail and verification stay with shared DNS.
