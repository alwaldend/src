## ADDED Requirements

### Requirement: Deploy the development Kustomization

A connected launch SHALL expose both management APIs on host loopback,
bootstrap the fresh guest once and apply `kustomize/dev` after the node
becomes Ready. The client configurations SHALL belong to that session
and stay outside the seed, cached disk and user's default contexts.

#### Scenario: Start a connected guest

- **WHEN** a developer starts the default QEMU target
- **THEN** the guest can pull images, the launcher bootstraps the node and applies the development manifests
- **AND** the guest remains available after deployment

#### Scenario: Reapply manifests

- **WHEN** the developer runs the deploy target for this running guest
- **THEN** it applies the current development Kustomization without starting or bootstrapping another guest
- **AND** it refuses to use an unrelated cluster if no session is available

#### Scenario: Stop or isolate a guest

- **WHEN** the guest exits or setup fails
- **THEN** the launcher stops outstanding setup work and removes its private files
- **AND** an isolated launch can still exercise the OS without any external deployment
