## Why

The current guidance presents Helm and Kustomize as equal choices for new deployments. The repository has deprecated Helm for new work.

## What Changes

Route new Kubernetes deployments to repo-kustomize. Keep Flux target selection in repo-infra and Helm maintenance in repo-helm.

## Capabilities

### Modified Capabilities

- `project-agents` covers the deployment choice and routing for Helm maintenance.

## Impact

Change skill guidance, routing and evaluation cases. Leave running services and existing deployment definitions alone.
