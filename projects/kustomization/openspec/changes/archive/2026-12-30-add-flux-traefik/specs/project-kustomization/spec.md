## ADDED Requirements

### Requirement: Reusable Traefik Ingress controller

The Traefik base SHALL use the native Kubernetes Ingress provider and a digest-pinned Forgejo image.

#### Scenario: Render the controller offline

- **WHEN** a cluster consumes the base
- **THEN** only HTTPS on TCP 443 reaches the non-root controller through the LoadBalancer Service
- **AND** the installation requests neither host ports nor NodePorts
- **AND** discovery of namespaced resources requires explicit RoleBindings and the ingress class is non-default
