## Why

The site needs private storage and a stable public address before the
server image is ready. VM replacement should preserve the DNS answer.

## What Changes

- Define a fixed instance group with zero VMs, network, firewall, service
  accounts and private content, state and config buckets. Encrypt
  ACME state and versioned server configuration with separate keys.
- Publish the checked-in startup configuration with rclone independently of the VM rollout.
- Provide a separate target to publish one rendered site at a time.
- Publish one reserved IPv4 address in the separate origin zone and
  use it directly in the group template.
- Accept only a ready image published in the site folder's deployment family.

## Capabilities

### New Capabilities

- `site-hosting` covers the dormant group, storage and direct VM routing.

### Modified Capabilities

None.

## Impact

Deploy the origin zone before applying the group template. The CNAME
and parent delegation remain separate. Reconcile the existing hosting
resources with the group at zero capacity. Retire the unused ACME
bucket after confirming it is empty.
