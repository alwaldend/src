## ADDED Requirements

### Requirement: Reusable External Secrets installation

The External Secrets base SHALL render the release offline with digest-pinned images and consistent webhook references.

#### Scenario: Render the base

- **WHEN** the base is rendered
- **THEN** all three deployments use the same mirrored index
- **AND** the webhook, certificate controller and validation clients agree on the Service namespace
