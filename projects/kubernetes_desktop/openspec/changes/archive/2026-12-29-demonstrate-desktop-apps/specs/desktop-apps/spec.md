## ADDED Requirements

### Requirement: Inspect a live desktop

The launcher SHALL provide a kubectl target bound to the connected guest.

#### Scenario: No ready guest

- **WHEN** a developer invokes the target before a session is ready
- **THEN** it fails without using the host's default cluster

#### Scenario: Populate an empty catalog

- **WHEN** the developer starts the guest without applications
- **THEN** GNOME starts without Firefox in the catalog
- **AND** applying the development manifests adds its template and launcher without starting the browser or replacing GNOME
- **AND** the client can distinguish available applications from running pods
