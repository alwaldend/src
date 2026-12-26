## 1. Mirror MetalLB

- [x] 1.1 Verify the upstream index digests and build the Images publication target.
- [x] 1.2 Verify the rendered Helm chart uses the corresponding Forgejo image references.

## Verification

The publisher built offline. The mirror staged both upstream multi-platform
indexes locally and ORAS resolved the recorded digests. The L2 Helm render
used exactly the corresponding Forgejo tags. No images were published.
