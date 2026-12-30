## ADDED Requirements

### Requirement: Reusable native MetalLB

The MetalLB Kustomization SHALL consume the vendored native base and pin the controller and speaker to Forgejo by digest.

#### Scenario: Render shared MetalLB resources

- **WHEN** the reusable base is built offline
- **THEN** it retains the upstream CRDs, privileged MetalLB namespace and webhook resources without embedding credentials
- **AND** it leaves address allocation and control-plane exceptions to the consuming cluster
