# Reusable Terraform modules

## Purpose

Provide reusable infrastructure declarations for Vault, virtual machines,
storage, and related services. This baseline was observed at repository
revision `550d7e79` on 2026-09-08. The collection remains in progress according
to its [README](../../../README.md). Sources for the
representative module contracts below are the
[AppRole module](../../../vault_approle/main.tf),
[transit-key module](../../../vault_transit_key/main.tf),
[backup-bucket module](../../../backup_bucket/main.tf), and
[module packaging](../../../vault_approle/BUILD.bazel).
These are declarative source contracts; no live provisioning is asserted.

## Requirements

### Requirement: Package reusable module source

The AppRole, transit-key, backup-bucket, and Proxmox VM module packages SHALL
each expose their `main.tf` through a same-named Bazel filegroup available to
repository subpackages.

#### Scenario: A repository target consumes a module

- **WHEN** a target depends on `//projects/tf_modules/vault_approle:vault_approle`
- **THEN** its declared source input includes the AppRole module's `main.tf`

### Requirement: Associate AppRoles with Vault identities and policies

The AppRole module SHALL declare an identity entity, backend alias, internal
group, and named AppRole with configurable token and secret-ID limits. Its
role policies SHALL combine the shared and AppRole-secret policies with caller
policies and the Yandex-folder policy unless that policy is disabled for the role.

#### Scenario: Caller disables the Yandex-folder role policy

- **WHEN** `disable_yc_folder_policy` is true
- **THEN** the role's policy list excludes the module's Yandex-folder policy while preserving shared, AppRole-secret, and caller policies

### Requirement: Separate transit encryption and decryption membership

The transit-key module SHALL declare a named Vault transit key, an encryption
policy and group, and a decryption policy and group. Decryptor member groups
SHALL also be included in the encryption group.

#### Scenario: A group is listed as a decryptor

- **WHEN** a caller adds a group ID to `decryptors_member_group_ids`
- **THEN** the module includes that group in both transit permission groups

### Requirement: Declare encrypted versioned backup storage

The backup-bucket module SHALL declare a versioned Yandex storage bucket with
default KMS encryption, grant read and write permissions to the supplied
service accounts, and store bucket identifiers in the caller-selected Vault
KV v2 location.

#### Scenario: Backup storage is configured

- **WHEN** the caller supplies the bucket name components, folder, service accounts, and Vault destination
- **THEN** the declarations bind bucket encryption to the module's KMS key and publish the bucket ID, folder ID, and bucket name to that Vault destination

### Requirement: Talos cluster on XCP-ng

The module SHALL create Talos NoCloud nodes through Xen Orchestra and
bootstrap one cluster using a caller-selected control plane.

#### Scenario: Provision independent node roles

- **WHEN** a caller supplies a control plane and workers
- **THEN** each VM has its own static address, machine configuration and four disks
- **AND** all nodes share the cluster identity and Kubernetes endpoint
- **AND** the module writes the client credentials and Kubernetes CA to the selected Vault KV v2 path without exporting credential outputs

#### Scenario: Isolate node storage by role

- **WHEN** a node is provisioned with the default layout
- **THEN** a 20 GiB system disk, a 32 GiB EPHEMERAL disk and a 16 GiB LOG disk keep logs separate from kubelet data
- **AND** a control plane receives a separate 20 GiB ETCD disk while a worker receives a 64 GiB CRI disk
- **AND** no data volume selector can select the system disk

#### Scenario: Validate topology

- **WHEN** the bootstrap node is missing or a worker, or node addresses collide
- **THEN** Terraform rejects the configuration before provisioning

#### Scenario: Advance the template

- **WHEN** the selected template changes
- **THEN** existing guests keep their disks and new guests use the new template

### Requirement: Caller-supplied Talos patches

The Talos module SHALL apply caller patches after its XCP-ng defaults,
in common, machine role and individual node order. Each scope SHALL be
optional and preserve the caller's patch order.

#### Scenario: Apply a site policy

- **WHEN** the caller supplies common DNS settings and a control-plane API rule
- **THEN** every node receives the DNS settings and only control planes receive the API rule

#### Scenario: Customize one worker

- **WHEN** a node patch overrides a scalar set by a worker patch
- **THEN** the selected worker gets the override and other workers retain their role setting

#### Scenario: Use only the module defaults

- **WHEN** the caller supplies no patches or network overrides
- **THEN** every node gets its hostname, static network, role-specific disks and gateway DNS without an API firewall rule
- **AND** the internal server CA is scoped to the Forgejo registry

#### Scenario: Customize node networking

- **WHEN** the caller supplies nameservers
- **THEN** those addresses replace the gateway default in order and an empty list omits the resolver patch
- **AND** disabling Forgejo trust independently omits the registry CA patch

### Requirement: Talos network identities

The module SHALL derive a stable locally administered MAC address for
each cluster name and node hostname pair.

#### Scenario: Reuse a node hostname

- **WHEN** two differently named clusters share a LAN and use the same hostname
- **THEN** the two VM NICs have different MAC addresses
- **AND** each NoCloud network configuration uses its own NIC address

### Requirement: Single-node Talos scheduling

The XCP-ng Talos module SHALL offer an explicit `single_node` option for
running workloads on a single control plane.

#### Scenario: Enable workloads on the only node

- **WHEN** the caller enables the option with one bootstrap control plane
- **THEN** the generated configuration removes its default control-plane scheduling taint and preserves the node labels
- **AND** caller patches still apply after the scheduling default

#### Scenario: Reject extra nodes

- **WHEN** the caller enables the option with more than one node
- **THEN** Terraform rejects the inventory before provisioning

#### Scenario: Preserve default scheduling

- **WHEN** the caller omits the option
- **THEN** Talos keeps its default scheduling policy even for a lone control plane

### Requirement: Talos VM memory limits

The Talos module SHALL accept an optional minimum memory per node and
keep the existing maximum and fixed RAM defaults.

#### Scenario: Request ballooning selectively

- **WHEN** a caller supplies a lower `memory_min_gib` on one node
- **THEN** the seeded VM receives that minimum and the `memory_gib` maximum in MiB
- **AND** other nodes without a minimum retain fixed memory at their own maximum

#### Scenario: Reject invalid bounds

- **WHEN** the requested minimum is below 1 GiB or above the maximum
- **THEN** Terraform rejects the configuration before provisioning

### Requirement: Default Flux authentication

The Talos module SHALL authenticate the cluster-specific Flux deployment
account on control planes by default and accept an explicit opt-out.

#### Scenario: Use default trust

- **WHEN** a managed cluster renders its configuration
- **THEN** the API verifies the Flux issuer, CA, cluster audience and exact deployment account subject
- **AND** the identity uses a separate username prefix without mapped groups
- **AND** a configured API allowlist includes the Flux source address

#### Scenario: Skip trust

- **WHEN** the caller sets `flux_disabled = true`
- **THEN** setup requires no Flux issuer lookup and adds no Flux authenticator or source address
- **AND** the caller's Vault login and administrator bindings remain available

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
