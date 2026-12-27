## 1. Implement and verify

- [x] 1.1 Test and configure the Git source, trust bundle and empty sync root.
- [x] 1.2 Update the example and diagram and verify the rendered chart, Kustomize output and Terraform values.

## Verification

The render and Terraform tests first reproduced the absent sync and CA.
Both passed after the change. The chart rendered the same CA used to
verify anonymous Git access to Forgejo master. Kustomize built zero
resources. The rendered diagram shows the shared source and separate
remote releases. No live deployment was requested.
