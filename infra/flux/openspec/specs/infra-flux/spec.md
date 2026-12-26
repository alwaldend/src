# Flux infrastructure specification

## Purpose

Define the Flux DNS, Vault identities, Talos bootstrap, and Terraform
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

### Requirement: Flux VM provisioning

Flux SHALL use an invocation-scoped Xen Orchestra session issued for the
Flux Vault AppRole to clone the pinned Talos NoCloud template. The VM
provisioning root SHALL manage the cluster secrets, generate the Talos
machine configurations and client credentials, and publish the client credentials
in the Flux AppRole's Vault KV.

#### Scenario: Provision the guest

- **WHEN** the Flux VM provisioning root is applied
- **THEN** the VM uses the existing Flux host address and the Talos template
- **AND** the VM receives its generated machine configuration at first boot
- **AND** the client assembled from Vault credentials and repository endpoints authenticates to the Talos management API
- **AND** the setup root bootstraps etcd on the control-plane node with the generated Talos client credentials

#### Scenario: Resolve the private Vault issuer

- **WHEN** a new or replacement control plane starts for the first time
- **THEN** Talos uses the DC1 resolver for DNS, including discovery of the Vault OIDC issuer

#### Scenario: Join a worker

- **WHEN** Terraform provisions the Flux nodes
- **THEN** `worker1` joins `controlplane1` through the stable Kubernetes endpoint with a worker machine configuration generated from the existing cluster secrets
- **AND** the worker can schedule ordinary workloads while the control plane retains its scheduling taint
- **AND** the control-plane firewall admits the worker's individual address on TCP 6443
- **AND** the worker verifies the Forgejo registry with the Vault server CA when pulling container images

#### Scenario: Replace the provisioned guest

- **WHEN** Terraform replaces `controlplane1` while retaining the managed cluster secrets
- **THEN** the new VM boots with the same cluster identity
- **AND** Terraform bootstraps etcd on the new Kubernetes node data disk
- **AND** a subsequent plan reports no changes

#### Scenario: Explicitly replace the cluster identity and VM

- **WHEN** an operator replaces `talos_machine_secrets.flux` and both Flux VMs
- **THEN** the replacement control plane and worker boot with fresh cluster credentials
- **AND** the updated Vault credentials authenticate with the new Talos CA

#### Scenario: Restrict the Kubernetes API port

- **WHEN** a client connects to TCP port `6443`
- **THEN** the ingress rule permits node-local and pod traffic, plus the worker, dev1, Vault, VictoriaMetrics and both shared gateways by individual host address
- **AND** the node drops connections from other sources arriving on its VM network interface
- **AND** the kubelet can use the anonymous `/livez` and `/readyz` probes

### Requirement: Terraform workload lifecycle

Terraform SHALL manage the Flux Operator and FluxInstance as ordered releases
using a dedicated state backend.

#### Scenario: Deploy to a bootstrapped cluster

- **WHEN** an operator applies the workload root
- **THEN** Terraform installs the mirrored operator and its CRDs before submitting the FluxInstance
- **AND** the launcher connects to the private Kubernetes API with the generated cluster CA and a Vault OIDC token
- **AND** Talos supplies the Flux Vault administrators' cluster role binding at Kubernetes bootstrap
- **AND** the instance selects the mirrored Flux controller images

### Requirement: Terraform ingress and certificate controllers

Flux SHALL install Traefik and cert-manager as Terraform-managed Helm releases
using pinned charts and images mirrored in Forgejo.

#### Scenario: Apply the workload root

- **WHEN** an operator applies the workload Terraform root
- **THEN** Terraform installs cert-manager with its CRDs and exposes Traefik HTTPS on the worker through a NodePort Service
- **AND** the Service uses local external traffic policy

### Requirement: Operator web access

Flux SHALL expose its Operator UI through both ingress gateways using Vault OIDC
and Kubernetes read-only permissions.

#### Scenario: Access the Operator from DC1

- **WHEN** a user on the DC1 LAN opens the Operator URL on TCP 443
- **THEN** DC1 DNS directs the browser to the LAN ingress for HTTPS termination and verified HTTPS proxying
- **AND** the Vault OIDC callback returns to the same origin
- **AND** the UI impersonates the signed-in user with the Kubernetes view role

#### Scenario: Sign in from outside DC1

- **WHEN** a client opens the Operator URL through public ingress
- **THEN** ingress requires a trusted client certificate before the Vault OIDC login

#### Scenario: Renew the backend certificate

- **WHEN** cert-manager reconciles the Operator ingress certificate
- **THEN** it uses a short-lived Kubernetes service account token to
  authenticate to the Vault signing role for the Operator hostname
- **AND** the token includes the Talos Kubernetes API audience for Vault's TokenReview request
- **AND** Vault checks the Talos service account issuer

### Requirement: External gateway discovery

Flux SHALL allow both shared gateways to reach the private Kubernetes API
and grant each a separate read-only identity scoped to external ingress.

#### Scenario: Discovery stays isolated

- **WHEN** a gateway authenticates with its discovery identity
- **THEN** it may watch Ingresses, Services, EndpointSlices and Secrets in infra-ingress-traefik-discovery
- **AND** the binding grants no writes or access to Flux workload Secrets

### Requirement: Operator ingress identities

The Operator ingress chart SHALL derive names from the Helm release and
qualify cluster-scoped roles and bindings with the release namespace.

#### Scenario: Install the Operator ingress

- **WHEN** the Flux workload root renders its ingress release
- **THEN** the Operator references the rendered CA ConfigMap and Issuer
- **AND** Vault accepts the issuer audience and service account selected by the release

### Requirement: Separate Flux node disks

Each Flux VM SHALL have separate virtual disks for the boot system,
Talos data, and Kubernetes node data.

#### Scenario: Provision Flux nodes with fresh disks

- **WHEN** Terraform provisions the Flux control plane and worker
- **THEN** Talos keeps its installation and `STATE` volume on the boot disk
- **AND** both nodes mount `EPHEMERAL` on their Talos data disks
- **AND** both nodes mount `KUBELET` on their Kubernetes node data disks
- **AND** the control plane mounts `ETCD` on its Kubernetes node data disk

### Requirement: In-place Talos patch upgrades

Flux SHALL apply routine Talos patches through the Talos API without replacing VMs, disks or the cluster identity.

#### Scenario: Advance a release

- **WHEN** an operator selects a newer patch and runs the upgrade
- **THEN** the control plane upgrades before the worker
- **AND** the cluster must be healthy and the expected OS and guest agent present before continuing

#### Scenario: Check or retry

- **WHEN** the operator checks the deployment or retries a partial upgrade
- **THEN** a check changes no nodes and a retry skips current nodes
- **AND** incompatible versions and downgrades stop before mutation

#### Scenario: Refresh a boot template

- **WHEN** only the selected NoCloud template changes
- **THEN** existing VMs retain their disks and new VMs use the new template

#### Scenario: Select a local installer

- **WHEN** a patch is applied
- **THEN** both nodes use the locally built Forgejo installer pinned by the Images project

#### Scenario: Select credentials for the cluster

- **WHEN** the setup root publishes management access
- **THEN** the write-only KV payload contains the Talos CA, client certificate and key and the Kubernetes CA
- **AND** the cluster declaration supplies public endpoints to provisioning, workloads and the upgrade command
