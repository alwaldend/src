# Flux infrastructure specification

## Purpose

Define the Flux DNS, Vault identities, and Terraform
workload configuration.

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

### Requirement: Terraform workload lifecycle

Terraform SHALL manage the Flux Operator and FluxInstance as ordered releases
on an existing cluster using a dedicated state backend.

#### Scenario: Deploy to a bootstrapped cluster

- **WHEN** a cluster owner supplies the API endpoint, CA and administrator binding
- **THEN** the workload root uses the Kubernetes CA and a Vault OIDC token
- **AND** Terraform installs the mirrored operator and its CRDs before submitting the FluxInstance
- **AND** the instance selects the mirrored Flux controller images

### Requirement: MetalLB ingress and certificate controllers

Flux SHALL install cert-manager, MetalLB and Traefik using pinned charts
and images mirrored in Forgejo. Terraform SHALL prepare the dedicated
privileged MetalLB namespace before installing MetalLB and its CRDs,
then configure the L2 pool before installing Traefik.

#### Scenario: Apply the workload root

- **WHEN** an operator applies the workload Terraform root
- **THEN** Terraform installs cert-manager with its CRDs and a non-root Traefik Deployment
- **AND** only the dedicated MetalLB namespace receives the privileged enforcement label

#### Scenario: Advertise the private ingress address

- **WHEN** the Flux workload root installs MetalLB on the single control plane
- **THEN** its speaker can announce the DC1 ingress A record's address despite the node exclusion label
- **AND** the pool contains only this address and permits only the Traefik namespace
- **AND** the node and Kubernetes API retain their own address

#### Scenario: Serve HTTPS under normal pod security

- **WHEN** the public gateway connects to the dedicated address on TCP 443
- **THEN** the LoadBalancer Service forwards to non-root Traefik on port 8443
- **AND** Traefik uses a regular Deployment without host ports, NodePorts or privileged enforcement

### Requirement: Operator web access

Flux SHALL use the same Operator URL, Vault OIDC login and read-only access
from both DNS views. Only the public gateway SHALL require a client certificate.

#### Scenario: Access the Operator from DC1

- **WHEN** a DC1 client resolves the Operator alias
- **THEN** it reaches cluster Traefik over HTTPS through the private ingress CNAME
- **AND** the browser validates the Vault-issued certificate for the Operator hostname without presenting a client certificate

#### Scenario: Sign in from outside DC1

- **WHEN** a user opens the Operator URL
- **THEN** public ingress requires a trusted client certificate before Vault login
- **AND** the callback returns to the same origin with the Kubernetes view role

#### Scenario: Renew the backend certificate

- **WHEN** cert-manager reconciles the Operator ingress certificate
- **THEN** it authenticates to Vault with a short-lived service account token
- **AND** Vault validates the Talos issuer and Kubernetes API audience

### Requirement: External gateway discovery

Flux SHALL grant the public gateway a read-only identity for external ingress.

#### Scenario: Discovery stays isolated

- **WHEN** the discovery chart is installed with defaults
- **THEN** only the public account can watch Ingresses, Services, EndpointSlices and Secrets in infra-ingress-traefik-discovery through its Role
- **AND** the binding grants no writes or access to Flux workload Secrets

### Requirement: Operator ingress identities

The Operator ingress chart SHALL derive names from the Helm release and
qualify cluster-scoped roles and bindings with the release namespace.

#### Scenario: Install the Operator ingress

- **WHEN** the Flux workload root renders its ingress release
- **THEN** the Operator references the rendered CA ConfigMap and Issuer
- **AND** Vault accepts the issuer audience and service account selected by the release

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

Flux SHALL let registered control planes discover its service account signing keys.
It SHALL enable object-level workload identity for Helm and create a dedicated
local deployment identity per registered target without granting it local workload access.

#### Scenario: Register Harbor

- **WHEN** Harbor is registered
- **THEN** the Flux API allows anonymous discovery and key reads alongside health checks
- **AND** the issuer record contains only the endpoint, source address and public Kubernetes CA
- **AND** the Flux cluster skips trust in itself
- **AND** the Harbor account in its own namespace has token automount disabled

### Requirement: Bootstrap platform Git sync

The FluxInstance SHALL request synchronization of `infra/flux/sync` from
`refs/heads/master` of `https://forgejo.alwaldend.com/alwaldend/src.git`.
Its release SHALL supply the internal server CA through a Secret containing
only `ca.crt` in the instance namespace.

#### Scenario: Bootstrap without registered targets

- **WHEN** the FluxInstance release renders without remote deployment accounts
- **THEN** it still configures Git sync and references its own CA Secret
- **AND** the Operator owns the GitRepository and Flux Kustomization
- **AND** the platform root selects hub manifests through an explicit Kustomize resources list

#### Scenario: Register a remote target

- **WHEN** a caller supplies a deployment target
- **THEN** the instance keeps the same Git sync and Helm workload identity configuration
- **AND** registration alone installs no project workload

### Requirement: Local Kustomize inputs

The FluxInstance SHALL configure kustomize-controller to require all Kustomize resources to come from the selected source artifact, regardless of registered deployment targets.

#### Scenario: An overlay references a remote base

- **WHEN** a Kustomization references an external URL or Git base, even at a pinned revision
- **THEN** the controller rejects the build
- **AND** the platform can still fetch its configured Git source and use vendored resources from that artifact
