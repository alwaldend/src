# molecule-cli Specification

## Purpose

Bazel packages Molecule with the Ansible commands selected by the repository
dependency lock.

## Requirements

### Requirement: Packaged Molecule CLI

The repository SHALL provide a Bazel-managed Molecule CLI with the Ansible
commands from its declared dependency lock.

#### Scenario: Display tool versions

- **WHEN** a developer runs `bazel run //tools/ansible:molecule -- --version`
- **THEN** the command reports the locked Molecule and Ansible versions

#### Scenario: Run an existing local scenario

- **WHEN** a developer invokes the packaged Molecule CLI from a scenario project
- **THEN** Molecule discovers the project's scenarios and invokes the packaged Ansible commands
- **AND** it returns the scenario's exit status
