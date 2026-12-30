## Decisions

Use two local Flux Kustomizations backed by the existing platform GitRepository. Wait for the native controller, CRDs and speaker before submitting the pool and advertisement to the admission webhook. Keep the installation outside Terraform bootstrap.

The sole node carries the external load balancer exclusion label. Override that check only in this cluster and strip the memberlist listener, key and mounts. The ingress reservation comes from Flux DNS. Check the explicit /32 projection against DNS offline, allow only the Traefik namespace and require explicit allocation.

## Verification

Render platform sync and follow each registered path offline. Check dependencies, images, single-node behavior, empty upstream webhook Secret and pool limits. No live changes are part of preparing the PR.
