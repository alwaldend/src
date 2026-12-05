## MODIFIED Requirements

### Requirement: Distinct local and global cloud DNS destinations

The NAS DNS declaration SHALL expose the NAS host and root names as A records
and distinguish the DC1 and global `cloud` aliases. The DC1 `cloud` alias SHALL
target `host1.dc1.ingress.alwaldend.com.` and the global alias SHALL target
`ingress.alwaldend.com.`. The DNS filegroup SHALL remain visible only within
the infrastructure tree.

#### Scenario: Consume DNS declarations for different views

- **WHEN** a DNS consumer selects the entries tagged `dc1` and `global`
- **THEN** the DC1 alias resolves through DC1 ingress and the global alias resolves through public ingress
