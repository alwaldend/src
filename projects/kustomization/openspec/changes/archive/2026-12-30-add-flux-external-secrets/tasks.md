## 1. External Secrets integration

- [x] 1.1 Install the pinned manifests under external-secrets.
- [x] 1.2 Verify the rendered RBAC, webhook references and mirrored images.

## Verification

The base renders 48 objects. The packaged Flux test verifies all three mirrored images, the webhook DNS name and Service namespace, controller watch scope and Secret permissions.
