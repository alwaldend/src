## 1. Bootstrap Git sync

- [x] 1.1 Test the instance, trust bundle, local sync path and controller settings offline.
- [x] 1.2 Combine the operator, public CA and FluxInstance in the Flux project's bootstrap package.
- [x] 1.3 Stage Terraform dependencies and preserve the operator resource addresses.
- [x] 1.4 Add the separate platform sync directory and document rollout and ownership.
- [x] 1.5 Verify the packaged inputs and compare all objects against the previous renders.

## Verification

The Terraform test failed with the separate builds. It passed with one build
and Kubernetes writes overridden. The namespace and four CRDs come first,
then nine operator and CA resources, then the instance. All 15 objects match
the previous renders. The initial sync build is empty.

Both packaged commands include the bootstrap and its bases. The offline
provider check also passed with an alternate DNS record and public CA.

On 2026-12-30 Forgejo served the anonymous Git endpoint over HTTPS with the
configured CA. Both controller tags matched the published digests. No live
Terraform plan, apply or cluster reconciliation ran for this change.
