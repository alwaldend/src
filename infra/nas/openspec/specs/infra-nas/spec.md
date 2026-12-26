# NAS infrastructure Specification

## Purpose

Describe the NAS project's AL configuration and the DNS records that route
clients to Nextcloud. The [TrueNAS service requirements](../truenas-services/spec.md)
cover appliance configuration and app networking.

## Requirements

### Requirement: Scoped NAS configuration packaging

The project SHALL declare its AL configuration through `//infra/nas:al`.
That configuration SHALL depend on the shared `//infra:al` configuration.
The project's Vault command map SHALL use its own AL target.

Sources: [project description](../../../README.md) and
[configuration and command targets](../../../BUILD.bazel).

#### Scenario: Inspect the NAS configuration and Vault packaging

- **WHEN** a maintainer inspects the NAS target declarations
- **THEN** the AL target includes `al.lua` and the shared infrastructure AL dependency
- **AND** the Vault command map references that NAS AL target

### Requirement: Distinct local and global cloud DNS destinations

The NAS SHALL publish a dedicated app address. The DC1 cloud alias SHALL
resolve to that address and the public alias SHALL use shared public ingress.

#### Scenario: Consume DNS declarations for different views

- **WHEN** a client resolves `cloud.alwaldend.com`
- **THEN** DC1 clients reach the app directly and public clients reach Traefik
