## ADDED Requirements

### Requirement: Configurable guest launch

The launcher SHALL read the VM resources, acceleration, GPU and network
policy from QEMU settings. The Talos generator SHALL take the API address
from that guest lease and apply the configured patches in order.

#### Scenario: Change a guest profile

- **WHEN** a developer changes the virtual hardware, DHCP start address or patch list
- **THEN** the next launch uses those values with the same base image
- **AND** the Kubernetes endpoint uses the first guest address

#### Scenario: Incomplete network policy

- **WHEN** a configuration omits the network isolation choice
- **THEN** the launcher rejects it before starting a guest
