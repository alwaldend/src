## Why

Give the site a public alias independent of the hosting address. The
original site delegation occupies the name needed for a CNAME.

## What Changes

- Replace the empty site zone with the origin zone in the same cutover.
- Delegate `yc.static-site.alwaldend.com` and alias the public site to it.
- Keep the reservation and its A record together in the hosting root.

## Capabilities

### New Capabilities

- `site-dns` covers the origin zone, delegation and public alias.

### Modified Capabilities

None.

## Impact

The DNS roots can run before the hosting project provisions the address.
