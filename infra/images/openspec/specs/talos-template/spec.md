# talos-template Specification

## Purpose

Bazel builds the Talos NoCloud disk and installer locally for XCP-ng import
and verified publication to Forgejo.

## Requirements

### Requirement: Local NoCloud template

The XCP-ng Talos importer SHALL consume the amd64 NoCloud disk assembled by Bazel with the pinned Xen guest agent.

#### Scenario: Prepare an import

- **WHEN** an operator builds the Talos import target
- **THEN** its input is the locally assembled compressed raw disk
- **AND** the build requires no Image Factory disk or live Xen Orchestra session

### Requirement: Publish the NoCloud installer

The Images project SHALL publish a locally built NoCloud installer to Forgejo and verify its pinned digest.

#### Scenario: Publish an upgrade

- **WHEN** the operator publishes the installer
- **THEN** the installer uses the same guest extension as the disk and the registry serves the reviewed digest
