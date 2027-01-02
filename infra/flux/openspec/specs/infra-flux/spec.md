# Flux infrastructure specification

## Purpose

Define the Flux cluster, DNS, Vault identities, issuer metadata, operator bootstrap and platform Git sync.

## Requirements

### Requirement: Standalone Flux DNS management

The Flux infrastructure project SHALL expose its site-local DNS declarations
through a standalone Terraform package authenticated with the existing
`src_infra_flux` Vault AppRole and its dedicated DNS state backend. The
project SHALL manage the Flux-specific AppRoles, policies, identity groups,
PKI, OIDC, and Transit configuration from a separate local root.

#### Scenario: Select the Flux DNS package

- **WHEN** a maintainer selects the Flux DNS Terraform package
- **THEN** it consumes the existing Flux DNS declaration and uses the
  component AppRole and DNS backend
- **AND** no Flux VM, host deployment, or cluster reconciliation package
  is required

#### Scenario: Reconcile a shared grant

- **WHEN** shared Vault reconciles a Forgejo, Harbor, or global grant for Flux
- **THEN** it resolves the Flux identities by their Vault names
- **AND** the Flux AppRole root owns the identities and component policies

### Requirement: Single-node Flux cluster

The Flux setup root SHALL provision a single schedulable XCP-ng control
plane with the shared Talos module using the Flux setup backend.

#### Scenario: Bootstrap without an existing Kubernetes login

- **WHEN** an operator selects the Flux setup root
- **THEN** it uses the control plane address and API endpoint from Flux DNS without a worker
- **AND** the VM has two vCPUs and a 2–4 GiB memory range
- **AND** the node trusts the Forgejo registry and accepts Vault OIDC with the Flux administrator group binding
- **AND** the API allowlist uses the node, pod network, deployment, Vault, monitoring, private gateway and registered target node addresses
- **AND** the module publishes the client credentials and Kubernetes CA at the Flux Vault path

### Requirement: Remote deployment identities

Cluster setup SHALL publish the public issuer metadata independently of the Flux deployment. Client subnets and issuer discovery authentication SHALL remain configured on the API. Setup SHALL NOT install workload identities or authorize anonymous discovery through RBAC.

Flux bootstrap SHALL grant `system:anonymous` only the built-in `system:service-account-issuer-discovery` role. It SHALL NOT create remote deployment identities.

#### Scenario: Register Harbor

- **WHEN** Harbor remains registered without a Flux installation
- **THEN** the issuer record contains only the endpoint, source address and public Kubernetes CA
- **AND** the Flux cluster skips trust in itself
- **AND** cluster setup alone grants no anonymous discovery access

#### Scenario: Discover the Flux issuer

- **WHEN** a registered target contacts the private API after bootstrap
- **THEN** it can retrieve the issuer document and advertised public keys without a token
- **AND** anonymous requests to list namespaces remain unauthorized

### Requirement: Flux Operator bootstrap

The [workload root](../../../tf/README.md) SHALL render one [bootstrap Kustomization](../../../bootstrap/kustomization.yaml) with the operator, public server CA and FluxInstance using the Kustomization provider and state independent of cluster setup.

#### Scenario: Install the bootstrap resources

- **WHEN** an administrator applies the workload root
- **THEN** it authenticates to the private API with a Vault-issued token and the cluster CA
- **AND** the namespace and CRDs precede the remaining resources
- **AND** the provider waits for the operator Deployment and CA ConfigMap before applying the FluxInstance

#### Scenario: Check the bootstrap boundary

- **WHEN** the local bootstrap is rendered
- **THEN** the root accounts for all its resources and uses the mirrored operator image
- **AND** it creates no Git credentials, ingress or remote deployment identity

### Requirement: Platform Git sync

The [FluxInstance](../../../bootstrap/instance.yaml) SHALL configure anonymous Forgejo HTTPS reads and reconcile the [platform sync root](../../../sync/kustomization.yaml) independently of bootstrap.

#### Scenario: Render the FluxInstance

- **WHEN** the bootstrap is built offline
- **THEN** it renders a public CA ConfigMap and one FluxInstance in `flux-system` using the mirrored release with source and Kustomize controllers
- **AND** the Kustomize controller rejects remote bases
- **AND** sync selects Forgejo `master` and `./infra/flux/sync` without a pull Secret
- **AND** source-controller mounts the public CA read-only alongside system trust

#### Scenario: Bootstrap the Git source

- **WHEN** the instance is applied
- **THEN** the operator manages the GitRepository and Flux Kustomization
- **AND** the platform sync path exists on the selected branch before activation and lists only resources intended for the hub

### Requirement: MetalLB on the Flux cluster

The platform sync SHALL install MetalLB from local manifests and reconcile the Layer 2 pool after the installation is ready.

#### Scenario: Install on a single control plane

- **WHEN** the Flux cluster reconciles the installation
- **THEN** the speaker can announce on the excluded control plane without memberlist gossip
- **AND** the cluster uses the platform Git source and waits for MetalLB before configuring addresses

#### Scenario: Reserve the ingress IP

- **WHEN** a Service requests the ingress address
- **THEN** the pool allows explicit requests only from the Traefik namespace and contains only the address reserved by Flux DNS
- **AND** the Layer 2 advertisement selects only this pool

### Requirement: Operator certificate issuer

Platform sync SHALL install cert-manager locally and reconcile a Vault Issuer scoped to the Flux Operator after the installation is ready.

#### Scenario: Authenticate without a stored token

- **WHEN** cert-manager authenticates to sign an operator certificate
- **THEN** it can request a token for the designated ServiceAccount in the operator namespace
- **AND** Vault can review the token against the Flux API using the endpoint and public CA managed by cluster setup
- **AND** the issuer uses the existing restricted signing role without a static credential

### Requirement: Private Traefik ingress

Flux SHALL reconcile Traefik on its own cluster after the MetalLB ingress pool is available.

#### Scenario: Claim the reserved listener

- **WHEN** the local Traefik Kustomization reconciles
- **THEN** its Service explicitly requests the pool containing the ingress address reserved by DNS
- **AND** discovery permissions cover only the Traefik and Flux namespaces for namespaced resources
- **AND** installing the controller alone creates no application route

### Requirement: Vault delivery of Operator credentials

The Flux cluster SHALL obtain the Operator web configuration using Kubernetes authentication and the dedicated Vault OIDC client read policy.

#### Scenario: Reconcile Operator credentials

- **WHEN** the External Secrets controller is ready
- **THEN** a namespaced generator reads only the existing Operator client and supplies its credentials to the web configuration Secret
- **AND** Git and the Flux bootstrap root receive no client secret

### Requirement: Authenticated Operator ingress

The Flux cluster SHALL serve the Operator dashboard over HTTPS at its reserved hostname with Vault OIDC login and read-only access for the configured Flux users group.

#### Scenario: Bootstrap without credentials

- **WHEN** the web configuration Secret does not exist yet
- **THEN** the Operator can reconcile the FluxInstance and start Git sync without serving an anonymous UI

#### Scenario: Publish the dashboard

- **WHEN** the issuer, Traefik and the Operator credential reconciliation are ready
- **THEN** platform sync requests a certificate from the namespaced Vault issuer and routes the Operator hostname only to pods configured to watch the web Secret
- **AND** the prefixed Vault users group receives the Kubernetes view role

### Requirement: Flux namespace ownership

The bootstrap root SHALL manage `flux-system` throughout its lifetime and keep the Namespace out of the FluxInstance inventory.

#### Scenario: Install or reconcile Flux

- **WHEN** the bootstrap and FluxInstance are rendered
- **THEN** bootstrap supplies the namespace with restricted Pod Security warnings and pruning disabled
- **AND** the FluxInstance omits the Namespace while retaining its controllers and Git sync

#### Scenario: Transfer an existing installation

- **WHEN** Flux Operator reconciles an inventory that previously included the namespace
- **THEN** the namespace retains its UID and the bootstrap provider's last-applied annotation survives subsequent reconciliations

### Requirement: Platform-managed deployers

Platform Git sync and Flux API setup SHALL share one list of target overlays. A local Kustomize build SHALL render a dedicated namespace and a matching deployment ServiceAccount per target with automatic token mounting disabled. The deployer configuration SHALL NOT grant hub permissions or register remote workloads.

#### Scenario: Register Harbor and a second target

- **WHEN** the target names are `harbor` and `lab`
- **THEN** the hub creates `harbor/harbor-deployer` and `lab/lab-deployer` in their respective namespaces
- **AND** each namespace is protected from automatic pruning while its deployer remains eligible for removal

#### Scenario: Reject a reserved namespace

- **WHEN** a target names the Flux namespace or a reserved Kubernetes namespace
- **THEN** the offline platform check rejects the target
