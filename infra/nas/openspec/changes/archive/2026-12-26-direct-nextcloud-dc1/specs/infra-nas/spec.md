## MODIFIED Requirements

### Requirement: Distinct local and global cloud DNS destinations

The NAS SHALL publish a dedicated app address. The DC1 cloud alias SHALL
resolve to that address and the public alias SHALL use shared public ingress.

#### Scenario: Consume DNS declarations for different views

- **WHEN** a client resolves `cloud.alwaldend.com`
- **THEN** DC1 clients reach the app directly and public clients reach Traefik
