## 1. Register Traefik

- [x] 1.1 Cover the reconciliation dependency, pool selection and discovery boundaries with a failing test.
- [x] 1.2 Add the local overlay and register it in the platform sync.
- [x] 1.3 Document the scope and verify both sync and the assembled workload offline.

## Verification

The render test caught both the missing registration and a Service still targeting port 443 in the pod. The Service now targets the named websecure port on 8443. The overlay renders ten resources. Negative checks rejected an unknown pool and cluster-wide Secret reads. Address allocation and in-cluster discovery require post-merge verification.
