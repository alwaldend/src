# Collection Packaging Specification

## Purpose

Let Bazel consumers assemble named Ansible collections from mapped sources
and combine them with locked dependencies for playbook execution.

## Requirements

### Requirement: Collection source mapping

A collection declared as `namespace.name` SHALL expose Galaxy metadata and
mapped content beneath `namespace/name`, preserving nested destinations.

#### Scenario: Package a role with renamed files

- **WHEN** a collection includes a role with a renamed file
- **THEN** the destination relative to the collection root retains the role's mapping

### Requirement: Collection search path

An assembled runtime SHALL expose local and locked collections under a single
`collections/ansible_collections` prefix in Ansible binary runfiles.

#### Scenario: Combine a local collection with the Galaxy lock repository

- **WHEN** Ansible searches the packaged collections directory
- **THEN** it discovers both the local collection and the locked dependencies by name
