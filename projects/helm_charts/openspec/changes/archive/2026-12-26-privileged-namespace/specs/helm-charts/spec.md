## ADDED Requirements

### Requirement: Privileged workload namespace

The shared chart SHALL create one explicitly named namespace with privileged
Pod Security enforcement and retain it on release removal.

#### Scenario: Prepare a workload namespace

- **WHEN** an administrator renders the chart with a dedicated target
- **THEN** the only resource is the requested Namespace with privileged enforcement
- **AND** audit and warning defaults are unchanged
- **AND** the namespace has the Helm keep annotation

#### Scenario: Reject an unsafe target

- **WHEN** the target is missing, invalid, `default`, prefixed with `kube-` or the release namespace
- **THEN** rendering fails
