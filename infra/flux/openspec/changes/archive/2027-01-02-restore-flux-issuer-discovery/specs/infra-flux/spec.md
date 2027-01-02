## MODIFIED Requirements

### Requirement: Remote deployment identities

Cluster setup SHALL publish the public issuer metadata independently of the Flux deployment. Client subnets and issuer discovery authentication SHALL remain configured on the API. Setup SHALL NOT install workload identities or authorize anonymous discovery through RBAC.

Flux bootstrap SHALL grant `system:anonymous` only the built-in `system:service-account-issuer-discovery` role. It SHALL NOT create remote deployment identities.

#### Scenario: Register Harbor

- **WHEN** Harbor remains registered without a Flux installation
- **THEN** the issuer record contains only the endpoint, source address and public Kubernetes CA
- **AND** the Flux cluster skips trust in itself
- **AND** cluster setup alone grants no anonymous discovery access

#### Scenario: Discover the Flux issuer

- **WHEN** a registered target contacts the private API after bootstrap
- **THEN** it can retrieve the issuer document and advertised public keys without a token
- **AND** anonymous requests to list namespaces remain unauthorized
