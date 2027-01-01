# development-deployment Specification

## Purpose

Define unified development host ownership and deployment while preserving state and machine-specific configuration.

## Requirements

### Requirement: Unified development deployment

The repository SHALL own both hosts under infra/dev and expose one packaged Ansible inventory and entry point with host-specific groups and variables. Existing runner activation, physical storage, account and package-backend behavior SHALL remain explicit and unchanged.

#### Scenario: Select either host

- **WHEN** the packaged deployment inventory is evaluated
- **THEN** secure1.dev.alwaldend.com and dev1.dev.alwaldend.com are present
- **AND** limiting to either host selects its appropriate configuration without applying the other host's storage or service tasks

#### Scenario: Deploy both host groups

- **WHEN** the shared Bazel deployment target runs
- **THEN** one standard Ansible invocation runs both host-specific plays under src_infra_dev
- **AND** that identity has no legacy service-secret or Terraform-state access

### Requirement: Consistent host and service identity

Secure1 SHALL resolve to 192.168.10.102 and dev1 SHALL resolve to 192.168.1.210. Dev1 application routes, DNS, ingress targets, and certificate scopes SHALL consistently use the new dev1.dev.alwaldend.com suffix while retaining ingress mTLS and loopback application listeners.

#### Scenario: Trace an application request

- **WHEN** a maintainer evaluates T3 Code or ComfyUI routing
- **THEN** the public name routes through ingress to its new dc1 target and matching backend TLS hostname

### Requirement: Unified DNS ownership and preserved work state

The development DNS root SHALL consume the canonical DNS document using
the `src_infra_dev` identity and its owner-specific backend. It SHALL preserve
existing record ownership and OpenSpec history. Offline validation SHALL
remain independent of live state changes.

#### Scenario: Inspect migration boundaries

- **WHEN** a maintainer reviews the consolidated roots
- **THEN** both hosts and dev1 services use one DNS root, identity and backend
- **AND** the recorded handoff accounts for legacy record ownership
- **AND** no live state-changing operation is required to validate source

### Requirement: Current deployment names and inputs

The inventory and playbooks SHALL identify secure1 and dev1. The secure1
play SHALL install the worker with its cached identity while retaining the
shared host role and host-specific account settings.

#### Scenario: Package the runner deployment

- **WHEN** the shared deployment configuration is built
- **THEN** it includes no OpenHands service secret reference
- **AND** secure1 receives the shared host role and the worker without a new registration-token lookup

### Requirement: No legacy Proxmox runner declaration

The owner SHALL NOT declare the old runner1 VM, its DNS record or the host1.forgejo-runner inventory entry. Secure1 and dev1 SHALL remain configured. This cleanup SHALL NOT mutate live infrastructure or Terraform state.

#### Scenario: Inspect runner desired state

- **WHEN** the current owner configuration is inspected
- **THEN** no Proxmox VM or Proxmox authentication/provider is declared
- **AND** only secure1 and dev1 remain in the deployment inventory

### Requirement: Verified SSH identity through host renames

The rollout SHALL retain strict SSH host verification. Dev1's managed known_hosts SHALL trust secure1 through the canonical server CA and declare dev1's public host key, verified from the local host filesystem and SSH handshake. Temporary old-name connection aliases SHALL NOT become persistent deployment defaults.

#### Scenario: Repeat deployment after cutover

- **WHEN** the normal shared deployment connects through the new DNS names
- **THEN** both host identities pass verification using the declared controller trust

### Requirement: OpenHands removal

Dev1 SHALL NOT install or start the OpenHands server or read its secret. The
completed one-time service, executable and dependency removal SHALL NOT remain
in the normal deployment playbook.

#### Scenario: Deploy after completed removal

- **WHEN** dev1 is deployed after OpenHands retirement
- **THEN** no OpenHands installation or removal task runs
- **AND** the retired service stays disabled and its executables remain absent

### Requirement: Recreated secure1 VM

The owner SHALL provision secure1 using its own XO identity and backend
with 8 CPUs, 4–16 GiB of dynamic RAM and a 500 GiB boot disk. It SHALL use
the canonical DNS address and hostname and keep the worker's cache on its
dedicated disk.

#### Scenario: Inspect secure1 provisioning

- **WHEN** a maintainer inspects the development VM definition
- **THEN** infra/dev owns the secure1 VM and its separate boot and cache disks
- **AND** the legacy VM and deployment identity are absent
- **AND** the guest has a 4096 MiB minimum and a 16384 MiB maximum

### Requirement: Enable native Android builds on managed hosts

The managed workstation and runner accounts SHALL select the Android NDK toolchains in this workspace.

#### Scenario: Use the repository checkout

- **WHEN** either account builds a native ARM64 Android target in the root workspace
- **THEN** Bazel selects the compiler from the account's configured NDK

#### Scenario: Use a workspace without Android support

- **WHEN** the workspace omits the Android toolchain configuration
- **THEN** the managed account does not add an unresolved NDK toolchain label
