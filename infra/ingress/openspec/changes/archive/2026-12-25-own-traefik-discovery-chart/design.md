## Decision

Bazel packages the default library under the ingress chart's charts directory.
Expose the archive and Chart.yaml to Flux for offline installation and version
selection. Keep the Terraform address and namespace. Use the release name
`discovery` for the first installation.
