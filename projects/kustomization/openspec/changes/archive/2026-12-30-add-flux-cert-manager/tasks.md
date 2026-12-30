## 1. Render cert-manager

- [x] 1.1 Consume the local release and pin all runtime images to Forgejo.
- [x] 1.2 Verify the solver and all three Deployments against the mirror inventory.

## Verification

The offline build preserved 49 upstream resources and used all four expected mirror digests. A changed CA injector digest in a scratch copy failed the integration test.
