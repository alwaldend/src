## MODIFIED Requirements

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
