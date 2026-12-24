## 1. Cut over DC1 Nextcloud DNS

- [x] 1.1 Point the DC1 `cloud` alias at the DC1 ingress hostname and validate the DNS declarations.
- [x] 1.2 Apply the NAS DNS root and verify the site-local answer and HTTPS route.

The original NAS DNS apply updated one DC1 CNAME in place. Its next plan showed no
changes. The site resolver returned `192.168.10.67` through the new CNAME,
and the public resolver returned the public ingress CNAME. Nextcloud's
status and login endpoints returned HTTP 200 from the site-local address
with the Vault server CA and without a client certificate.

- [x] 1.3 Check both Nextcloud aliases against the split ingress records.

The offline DNS check resolved both aliases through the shared name to
the expected gateways. This follow-up has not been deployed.
