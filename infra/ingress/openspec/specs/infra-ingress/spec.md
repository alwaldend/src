# Infrastructure ingress

## Purpose

Describe Yandex Cloud ingress provisioning, the RouterOS WireGuard connection,
and the Ansible-managed Traefik configuration. The baseline covers checked-in
desired state, not a live routing or availability observation.

Original baseline source revision: `550d7e79b1f5fdbc2b6017b75178471d6914082f`.
Observation date: 2026-09-08. Sources are linked in full; no excerpts are used.

Sources: [component contract](../../../README.md),
[VM resources](../../../tf_setup/yc/vms.tf),
[WireGuard resources](../../../tf_setup/yc/wireguard.tf),
[deployment playbook](../../../ansible/playbook_deploy.yaml),
[Traefik entry points](../../../ansible/files/traefik.toml), and
[Traefik routes](../../../ansible/files/traefik_dynamic.toml).

## Requirements

### Requirement: Provision ingress hosts from the declared host map

Terraform SHALL create addresses, encrypted boot disks, and instances for the
active `local.vpc` entries, using the shared cloud-init source. The baseline
active map SHALL contain `host1` in `ru-central1-d`; the commented `host2` entry
SHALL NOT be treated as an enabled resource declaration.

#### Scenario: Evaluate the baseline host configuration

- **WHEN** the checked-in ingress Terraform configuration is evaluated
- **THEN** instance resources are declared for `host1`
- **AND** its boot disk references the declared KMS symmetric key
- **AND** instance metadata includes the shared cloud-init content

### Requirement: Connect declared hosts through WireGuard

The RouterOS configuration SHALL declare the `ingress-vpc` interface and a peer
for each active ingress host. Peer endpoints SHALL use the corresponding cloud
address, and allowed addresses SHALL come from the Ansible inventory's `wg_ip`.

#### Scenario: Configure an ingress peer

- **WHEN** an ingress host is present in the active Terraform host map
- **THEN** its WireGuard peer uses the host's declared public and preshared key
  variables and inventory address
- **AND** the interface belongs to the configured LAN, forwarding, and ICMP lists

### Requirement: Route to backend addresses that do not return to ingress

Each `traefik_services` backend target MUST resolve from the ingress hosts
without resolving back to ingress. The service owner SHALL declare the dedicated
site-local address. Generated HTTPS backend transports SHALL use the service
hostname as TLS server name.

#### Scenario: Add a service behind ingress

- **WHEN** a service is added to `traefik_services`
- **THEN** its host route forwards to `https://` followed by its backend target
- **AND** that target is a dedicated site-local address defined by the service
  owner
- **AND** backend TLS uses the service's configured hostname

### Requirement: Deploy Traefik with HTTPS and client-certificate authentication

The ingress playbook SHALL apply the host, WireGuard, and Traefik roles. The
Traefik templates SHALL redirect the web entry point to HTTPS and configure
default TLS client authentication as `RequireAndVerifyClientCert` using the
configured client CA file.

#### Scenario: Render the ingress TLS configuration

- **WHEN** the Ansible role renders the checked-in Traefik templates
- **THEN** port 80 redirects to the secure entry point
- **AND** the default TLS options require a certificate verified against the
  configured client CA

### Requirement: Route the Flux Operator through public ingress

The public Traefik gateway SHALL require client certificates for public
Operator traffic and verify upstream TLS. DC1 SHALL use direct HTTPS.

#### Scenario: Render shared Traefik

- **WHEN** the public route is rendered
- **THEN** it requires a client certificate and connects over WireGuard to TCP 443 on the MetalLB address from the Flux ingress DNS record
- **AND** it verifies the backend certificate against the Operator name

#### Scenario: Connect through DC1

- **WHEN** the Operator hostname is resolved
- **THEN** the global CNAME points to public ingress and the DC1 CNAME points to the private MetalLB address through the Flux ingress name

#### Scenario: Prepare pod routing

- **WHEN** ingress evaluates the Flux pod route inventory
- **THEN** only the control-plane subnet receives a route and a matching firewall guard

### Requirement: Private Prometheus metrics

Ingress SHALL serve Traefik metrics on a dedicated port whose incoming
firewall rule is restricted to the VictoriaMetrics guest.

#### Scenario: Scrape an active ingress host

- **WHEN** VictoriaMetrics requests metrics through the ingress WireGuard address
- **THEN** Traefik responds with Prometheus metrics.

### Requirement: Authenticated ingress probe

Public ingress SHALL request a certificate for the exact ingress domain and
require a verified client certificate on every path.

#### Scenario: Probe an arbitrary path

- **WHEN** an authenticated client requests any path on the ingress hostname
- **THEN** Traefik returns HTTP 418 with no body without contacting an upstream

#### Scenario: Omit the client certificate

- **WHEN** a client connects without a client certificate
- **THEN** Traefik rejects the connection before returning an HTTP response
