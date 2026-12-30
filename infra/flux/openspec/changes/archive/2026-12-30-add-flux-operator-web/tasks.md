## 1. Operator access

- [x] 1.1 Exercise bootstrap, routing and authorization boundaries offline.
- [x] 1.2 Configure the Operator watcher and reconcile HTTPS ingress with read-only Vault access.
- [x] 1.3 Document rollout and validate the rendered resources.

## Verification

The offline bootstrap and ingress tests failed without the watcher and sync registration, then passed with the patch. Rendered selectors match the authenticated pod and exclude the upstream pod. The OIDC and public route tests pass. The live issuer and ExternalSecret were ready before rollout. Deployment and interactive login remain separate operational steps.
