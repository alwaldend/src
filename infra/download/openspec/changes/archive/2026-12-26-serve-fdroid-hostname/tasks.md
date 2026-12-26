## Implementation

- [x] Declare the CNAME and configure HTTPS static serving on both download hosts.
- [x] Verify DNS and routing offline.

## Archive review

DNS aliases fdroid to download and Traefik routes it to the isolated Nginx
infra/fdroid document root.
