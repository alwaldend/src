## MODIFIED Requirements

### Requirement: Caller-supplied Talos patches

The Talos module SHALL apply caller patches after its XCP-ng defaults,
in common, machine role and individual node order. Each scope SHALL be
optional and preserve the caller's patch order.

#### Scenario: Apply a site policy

- **WHEN** the caller supplies common DNS settings and a control-plane API rule
- **THEN** every node receives the DNS settings and only control planes receive the API rule

#### Scenario: Customize one worker

- **WHEN** a node patch overrides a scalar set by a worker patch
- **THEN** the selected worker gets the override and other workers retain their role setting

#### Scenario: Use only the module defaults

- **WHEN** the caller supplies no patches or network overrides
- **THEN** every node gets its hostname, static network, role-specific disks and gateway DNS without an API firewall rule
- **AND** the internal server CA is scoped to the Forgejo registry

#### Scenario: Customize node networking

- **WHEN** the caller supplies nameservers
- **THEN** those addresses replace the gateway default in order and an empty list omits the resolver patch
- **AND** disabling Forgejo trust independently omits the registry CA patch
