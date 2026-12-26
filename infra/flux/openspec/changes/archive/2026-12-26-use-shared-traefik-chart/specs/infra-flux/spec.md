## MODIFIED Requirements

### Requirement: Terraform ingress and certificate controllers

Flux SHALL install cert-manager and the shared Traefik host port chart
as Terraform-managed Helm releases using pinned upstream charts and
images mirrored in Forgejo.

#### Scenario: Apply the workload root

- **WHEN** an operator applies the workload Terraform root
- **THEN** Terraform installs cert-manager with its CRDs and a non-root Traefik DaemonSet
- **AND** the single node maps TCP 443 to HTTPS on 8443 with a ClusterIP Service
- **AND** a rolling update releases the host port before replacing the pod

#### Scenario: Restrict the host port exception

- **WHEN** a pod is admitted in the dedicated Traefik namespace
- **THEN** a validating admission policy denies privileged containers and host ports other than TCP 443
- **AND** all other namespaces retain their existing Pod Security settings
