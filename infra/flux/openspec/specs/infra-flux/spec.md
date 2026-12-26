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
