## MODIFIED Requirements

### Requirement: On-demand application windows

The helper SHALL launch Firefox in its own non-privileged pod on the
existing Wayland display only when requested.

#### Scenario: Open and close Firefox

- **WHEN** the user launches Firefox from GNOME
- **THEN** the browser opens on the guest display without a Kubernetes token
- **AND** closing the browser lets its pod terminate without restarting it

#### Scenario: Activate the launcher twice

- **WHEN** the user launches Firefox again while it is starting or running
- **THEN** only one browser Job may use the profile
- **AND** a superseded pending launch cannot start after its replacement
- **AND** the helper preserves a running browser even when the Job controller has yet to report it ready

#### Scenario: Reopen Firefox during shutdown

- **WHEN** Firefox exits and the first Job status read on reactivation still reports the previous launch as running
- **THEN** the helper rechecks the Job and uses its pod’s container state if the Job still looks active
- **AND** a reported exit leads to another launch attempt after cleanup
- **AND** concurrent activations still share one replacement Job
