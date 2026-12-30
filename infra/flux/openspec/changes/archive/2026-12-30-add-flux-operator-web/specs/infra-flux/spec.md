## ADDED Requirements

### Requirement: Authenticated Operator ingress

The Flux cluster SHALL serve the Operator dashboard over HTTPS at its reserved hostname with Vault OIDC login and read-only access for the configured Flux users group.

#### Scenario: Bootstrap without credentials

- **WHEN** the web configuration Secret does not exist yet
- **THEN** the Operator can reconcile the FluxInstance and start Git sync without serving an anonymous UI

#### Scenario: Publish the dashboard

- **WHEN** the issuer, Traefik and the Operator credential reconciliation are ready
- **THEN** platform sync requests a certificate from the namespaced Vault issuer and routes the Operator hostname only to pods configured to watch the web Secret
- **AND** the prefixed Vault users group receives the Kubernetes view role
