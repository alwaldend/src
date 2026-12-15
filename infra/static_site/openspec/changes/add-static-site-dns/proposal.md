## Why

Delegate `static-site.alwaldend.com` without starting a website. The DNS
configuration must work before hosting has an address.

## What Changes

- Give the site AppRole read access to the global DNS credential.
- Manage a public Yandex zone and separate parent NS records in Cloudflare.
- Defer the apex A record until the public address exists.

## Capabilities

### New Capabilities

- `site-dns` covers delegation and the optional apex address.

### Modified Capabilities

None.

## Impact

Only the site DNS roots and the provisioning role change. Hosting and
other names in the parent zone stay independent.
