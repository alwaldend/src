## 1. Guide Kubernetes deployment work

- [x] 1.1 Cover the Kustomize and Helm routes and new deployment decisions.
- [x] 1.2 Connect the first-party Kustomize workflow to the remote Flux registration procedure.
- [x] 1.3 Check both render paths, skill routing, discovery and the offline evaluations.

## Verification

The routing test initially missed both skills and passed after the routing update. Discovery, validation and the offline evaluation configurations passed. The pinned kubectl rendered a fixture with a local base, namespace, image digest and patch. The separate hub build contained only the target ConfigMap and remote Kustomization.
