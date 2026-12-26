## ADDED Requirements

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

- **WHEN** no patches are supplied
- **THEN** the module generates the hostname, static NoCloud network and role-specific disk layout without adding site DNS or API rules
