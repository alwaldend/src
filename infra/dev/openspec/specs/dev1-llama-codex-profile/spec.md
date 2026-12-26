# dev1-llama-codex-profile Specification

## Purpose

An opt-in Ansible command installs a separate Codex home on dev1 for the model
discovered on a llama.cpp rental.

## Requirements

### Requirement: Install the llama Codex home on dev1

The dev Ansible package SHALL expose an opt-in command that installs an isolated
Codex home for the rental model on dev1.

#### Scenario: Install with the rental ready

- **WHEN** an operator runs the profile command with working dev SSH and llama Vault authentication
- **THEN** the managed dev1 user receives a Codex home that launches the discovered model through the llama package's Codex command
