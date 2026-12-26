## ADDED Requirements

### Requirement: Talos network identities

The module SHALL derive a stable locally administered MAC address for
each cluster name and node hostname pair.

#### Scenario: Reuse a node hostname

- **WHEN** two differently named clusters share a LAN and use the same hostname
- **THEN** the two VM NICs have different MAC addresses
- **AND** each NoCloud network configuration uses its own NIC address
