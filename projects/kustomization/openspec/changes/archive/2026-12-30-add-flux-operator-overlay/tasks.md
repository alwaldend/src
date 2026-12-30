## 1. Add the operator overlay

- [x] 1.1 Reference the vendored base and select the mirrored image by digest.
- [x] 1.2 Verify the offline render and document the bootstrap boundary.

## Verification

The pinned renderer produced the same 13 objects as the base, including four CRDs and the operator's cluster-admin binding. Only the Deployment image changed. There was no Secret or FluxInstance. The Bazel test confirmed the upstream tag and mirror digest.
