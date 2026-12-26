## 1. Configuration and validation

- [x] 1.1 Update the global CNAME and document split-view behavior; pass DNS validation and inspect a one-record DNS-only plan.
- [x] 1.2 Verify the linked Yandex-only Traefik redirect in an isolated pinned-binary fixture, including path/query and local exclusion.

## 2. Public routing

- [x] 2.1 Apply only the reviewed public CNAME plan and Yandex Traefik configuration; retain scoped operation results.
- [x] 2.2 Verify public DNS, trusted HTTPS redirects, unchanged local resolution and download responses; record remaining limits.

## Archive review

Split DNS, Yandex-only redirect and Go metadata routes match the contract. The
discovery correction has isolated fixture evidence only.
