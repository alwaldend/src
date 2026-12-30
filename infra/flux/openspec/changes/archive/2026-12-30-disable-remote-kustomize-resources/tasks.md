## 1. Enforce local inputs in Flux

- [x] 1.1 Test the controller arguments with and without a remote deployment target.
- [x] 1.2 Patch kustomize-controller, bump the chart version and document the source artifact boundary.
- [x] 1.3 Verify the rendered arguments, existing Helm identity and platform Git sync offline.

## Verification

The new test failed on the previous chart both with Harbor and without any targets. It passed with the controller flag. Helm lint and offline Terraform checks passed. Applying the rendered patches to sample Deployments for all seven controllers preserved existing arguments and added the restriction only to kustomize-controller.
