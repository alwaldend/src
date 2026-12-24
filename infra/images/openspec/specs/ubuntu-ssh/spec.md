# ubuntu-ssh Specification

## Purpose

Provide locked OpenSSH packages for Ubuntu workers without changing the base image.

## Requirements

### Requirement: Custom worker startup

Ubuntu image builds SHALL provide pinned OpenSSH packages for opt-in consumers.

#### Scenario: Entrypoint rental

- **WHEN** a worker selects OpenSSH
- **THEN** it can start the server offline without changing the shared base
