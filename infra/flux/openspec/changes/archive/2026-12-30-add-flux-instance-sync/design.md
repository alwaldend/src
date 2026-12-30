## Decisions

Render one Kustomization in `infra/flux/bootstrap/`. The Flux project owns the instance and composes the reusable operator and server CA bases. Keep the Git sync root separate so Flux never reconciles its own bootstrap.

The provider groups the FluxInstance with its operator and CA. Keep the existing Terraform addresses for the namespace, CRDs and operator. Apply the CA with the operator and defer the instance until the Deployment is ready and the ConfigMap exists.

Start with an empty resource list in `infra/flux/sync/`. Only trusted platform changes may add resources there. The branch must contain this path before rollout.

## Verification

Compare all rendered objects with the previous builds and test the Terraform stages with Kubernetes operations overridden. Check the release against the image inventory and the trust bundle against the repository CA.
