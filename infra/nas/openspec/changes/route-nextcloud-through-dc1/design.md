## Context

DC1 and global DNS serve different destinations for `cloud.alwaldend.com`.
The DC1 alias currently points to the NAS management hostname.

## Decisions

Target the DC1 ingress hostname with the existing DC1 CNAME. Keep the
separate `dc1.cloud.alwaldend.com` address as the Traefik backend.

## Rollout

Deploy the Nextcloud router and its Vault ACME authorization first. Apply
the NAS DNS root, then verify the CNAME and the HTTPS route.
