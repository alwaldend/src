## Context

DC1 and global DNS serve different destinations for `cloud.alwaldend.com`.
The shared ingress name selects the gateway in each view.

## Decisions

Target the shared ingress hostname with the existing DC1 CNAME. Keep the
separate `dc1.cloud.alwaldend.com` address as the Traefik backend.

## Rollout

Deploy the Nextcloud router and its Vault ACME authorization first. Apply
the ingress DNS root and wait for the old public address to expire in DC1.
Verify the local gateway address and Nextcloud health before applying the
NAS DNS root. Verify the CNAME and the HTTPS route again afterward.
