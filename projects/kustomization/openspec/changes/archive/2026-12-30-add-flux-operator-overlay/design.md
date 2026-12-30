## Decisions

Keep the reusable overlay in `flux-operator/`. Reference the vendored directory and use the Kustomize image transformer. Retain the upstream namespace and permissions. Keep the FluxInstance and credentials outside this overlay.

## Verification

Stage both directories at their repository-relative paths for Bazel. Render the same overlay directly from the checkout and compare its output with the base and the mirror inventory.
