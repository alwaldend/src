## ADDED Requirements

### Requirement: Mirrored Traefik chart input

[Bazel](../../../../../third_party/io_traefik_traefik/chart.bzl) SHALL expose
the mirrored Traefik chart to the shared Helm project using the same
version and digest as the [mirror inventory](../../../../../third_party/io_traefik_traefik/artifacts.json).

#### Scenario: Package the upstream chart

- **WHEN** Bazel retrieves the chart archive
- **THEN** the selected version comes from the Traefik inventory and a digest mismatch fails the download
