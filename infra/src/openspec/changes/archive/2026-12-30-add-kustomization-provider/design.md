## Decisions

Use the repository's existing provider archive extension and filesystem mirror. Check the registry digest against the publisher's release checksums before pinning the ZIP. Keep the provider opt-in. The mirror owner must verify the archive again on upgrades.

## Verification

Run the pinned Terraform CLI against a local test fixture to check that the provider can transform and render YAML without a Kubernetes API. Keep the existing missing-provider and cache isolation tests intact.
