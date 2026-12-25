# Helm charts

## Purpose

Share release-scoped Kubernetes templates across first-party charts.

## Requirements

### Requirement: Offline release helpers

Bazel SHALL package the shared name and label templates as a Helm library
without application resources.

#### Scenario: Use a consuming chart

- **WHEN** a consumer renders the six default helpers with the same inputs as Helm's scaffold
- **THEN** names, chart labels, selectors and service account selection match the scaffold
