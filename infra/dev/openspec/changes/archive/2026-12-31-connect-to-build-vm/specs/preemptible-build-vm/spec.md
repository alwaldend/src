## ADDED Requirements

### Requirement: Authenticated build session

The development SSH command SHALL use the dev SSH signer and require a
trusted host key for the selected builder address.

#### Scenario: Connect after provisioning

- **WHEN** an operator supplies the builder address and matching trusted host key file
- **THEN** the command uses the cloud-init account and dev certificate
- **AND** an unknown host key prevents login

### Requirement: Rental build prerequisites

The operator SHALL be able to install the Linux build tools and QEMU
libraries on the rental without targeting either permanent development host.

#### Scenario: Prepare the rental

- **WHEN** the operator runs the builder playbook against a verified address
- **THEN** the guest receives the missing Fedora packages for the build
- **AND** a second run with the prerequisites present skips installation

#### Scenario: Install Android tools on a new builder

- **WHEN** the builder lacks the repository Android packages
- **THEN** the builder runs the shared installer with the repository package list
- **AND** the installed SDK and selected NDK are available to the build user
- **AND** a second run skips the package download
