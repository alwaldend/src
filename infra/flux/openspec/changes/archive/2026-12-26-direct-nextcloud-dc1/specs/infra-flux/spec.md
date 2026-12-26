## MODIFIED Requirements

### Requirement: Operator web access

Flux SHALL expose its Operator UI through public ingress using client TLS
authentication, Vault OIDC and Kubernetes read-only permissions.

#### Scenario: Access the Operator from DC1

- **WHEN** a DC1 client resolves the Operator alias
- **THEN** it reaches the same public gateway as an external client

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
