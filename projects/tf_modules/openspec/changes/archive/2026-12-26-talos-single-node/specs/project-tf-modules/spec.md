## ADDED Requirements

### Requirement: Single-node Talos scheduling

The XCP-ng Talos module SHALL offer an explicit `single_node` option for
running workloads on a single control plane.

#### Scenario: Enable workloads on the only node

- **WHEN** the caller enables the option with one bootstrap control plane
- **THEN** the generated configuration removes its default control-plane scheduling taint and preserves the node labels
- **AND** caller patches still apply after the scheduling default

#### Scenario: Reject extra nodes

- **WHEN** the caller enables the option with more than one node
- **THEN** Terraform rejects the inventory before provisioning

#### Scenario: Preserve default scheduling

- **WHEN** the caller omits the option
- **THEN** Talos keeps its default scheduling policy even for a lone control plane
