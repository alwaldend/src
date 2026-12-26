## 1. Deployment

- [x] 1.1 Allow its AppRole to read the dedicated RouterOS credential alongside its existing Cloudflare token.
- [x] 1.2 Verify the website DNS plan and effective Vault permissions.

## 2. API writer membership

- [x] 2.1 Enroll website and printers and allow the provisioner to publish per-AppRole credentials.
- [x] 2.2 Verify access and retire the old grants.

## Archive review

The website uses global DNS plus its own shared MikroTik login.
approles_dns.tf assigns both website and printers directly to the API writer
group.
