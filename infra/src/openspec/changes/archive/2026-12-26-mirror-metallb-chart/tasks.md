## 1. Stage the MetalLB chart

- [x] 1.1 Pin and pull the chart through the shared mirror.
- [x] 1.2 Lint and render the archive with Forgejo overrides and verify the image set.

## Verification

The shared pull target staged chart 0.16.2 with the upstream Helm index
digest. Strict Helm lint passed. Both `metallb` and `lan` renders contained
the pool and L2 advertisement CRDs and exactly the two Forgejo image tags
from the inventory. No release was installed.
