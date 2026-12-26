## ADDED Requirements

### Requirement: Optional Flux administration

The Talos module SHALL grant no Flux permissions by default. With `flux_admin = true` it SHALL bind only the target's mapped Flux user to `cluster-admin` using an inline manifest on control planes.

#### Scenario: Enable and withdraw the bootstrap grant

- **WHEN** a caller opts in
- **THEN** the API verifies the same exact audience and subject and maps the user with the `flux-admin:` prefix
- **AND** workers receive no administrator binding
- **WHEN** the caller turns the flag off and the API servers reload
- **THEN** the ordinary `flux:` user cannot match a retained administrator binding

#### Scenario: Reject conflicting settings

- **WHEN** the caller enables both `flux_disabled` and `flux_admin`
- **THEN** Terraform rejects the configuration
