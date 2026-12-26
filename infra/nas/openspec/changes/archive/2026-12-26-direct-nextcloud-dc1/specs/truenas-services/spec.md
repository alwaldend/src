## MODIFIED Requirements

### Requirement: Direct declarations for adopted resources

The NAS SHALL retain existing storage and app addresses in Terraform and
manage the physical interface, routing, resolver, UI binding and Nextcloud
network settings. App secrets SHALL remain on the appliance.

#### Scenario: Simplify the adopted configuration

- **WHEN** the interface is adopted
- **THEN** the nine original imported Terraform addresses keep deletion protection and require no moves

#### Scenario: Separate management and application TLS

- **WHEN** the NAS root configures the LAN
- **THEN** management keeps its reserved address, gateway and resolver
- **AND** Nextcloud publishes HTTPS only on its dedicated address on TCP 443
- **AND** the app retains its existing certificate and non-network settings
