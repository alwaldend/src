## Decisions

Read the upstream Alpine controller list from the pinned operator image. Verify all seven indexes against GHCR and resolve the CLI separately. Preserve the existing single publisher and the complete multi-platform indexes.

## Verification

Render the local overlay against the vendored base. Match the upstream operator tag and the rendered Forgejo digest to the operator inventory. Check the Flux 2.10.2 mirror separately by digest.
