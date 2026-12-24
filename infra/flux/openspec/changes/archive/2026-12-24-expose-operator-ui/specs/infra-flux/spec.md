## ADDED Requirements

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
