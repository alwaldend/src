## 1. Production

- [x] 1.1 Test redirects and independent storage. Boot the release image with disposable storage.
- [x] 1.2 Publish and provision the guest. Verify origin content, HTTP redirects and trusted HTTPS.
- [x] 1.3 Switch public production DNS and verify both hostnames, staging and Terraform reconciliation.
- [x] 1.4 Diagram public routing, guest isolation and retained ACME storage.

## Rollout evidence, 2026-12-13 UTC

Yandex rejected a static IP at the cloud quota. The second apply reused
the five completed resources and attached a dynamic IP as in staging.
Terraform now tracks it in the production A record.

The origin served the release before the 17:17:59 apex switch. Initial TLS
checks failed on both public names. After the ACME retry interval, both
certificates validated at 17:19. The homepage, projects, docs and stylesheet
matched the release hashes. HTTP and HTTPS alias redirects retained the
path and query. Staging, DC1 and Download remained reachable. Both website
Terraform roots reported no changes.
