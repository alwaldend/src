## ADDED Requirements

### Requirement: Vault delivery of Operator credentials

The Flux cluster SHALL obtain the Operator web configuration using Kubernetes authentication and the dedicated Vault OIDC client read policy.

#### Scenario: Reconcile Operator credentials

- **WHEN** the External Secrets controller is ready
- **THEN** a namespaced generator reads only the existing Operator client and supplies its credentials to the web configuration Secret
- **AND** Git and the Flux bootstrap root receive no client secret
