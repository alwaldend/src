## Why

Give the site a stable hostname while Compute manages the changing
addresses of the group's VMs. The original site delegation occupies the
name needed for a CNAME.

## What Changes

- Replace the empty site zone with the origin zone in the same cutover.
- Delegate `yc.static-site.alwaldend.com` and alias the public site to it.
- Let Compute own address records. Remove the optional static IP lookup.

## Capabilities

### New Capabilities

- `site-dns` covers the origin zone, delegation and public alias.

### Modified Capabilities

None.

## Impact

Only DNS configuration changes. The hosting project registers VM
addresses separately. The live delegation remains unchanged until cutover.
