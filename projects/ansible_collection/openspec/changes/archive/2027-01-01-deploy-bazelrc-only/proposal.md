## Why

Updating a developer's Bazel configuration currently selects the tool
installation tasks as well. The dev play also manages storage under that tag.

## What Changes

Tag the existing Bazel configuration copy independently.

## Capabilities

### Modified Capabilities

- `host-deployment-safety` covers isolated updates to the account configuration.

## Impact

Existing deployments retain their task selection. Validate the new
selection in both dev plays.
