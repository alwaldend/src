# llama-web-login-access Specification

## Purpose

A dedicated Vault reader group gives global administrators access to the llama
web login and its version metadata.

## Requirements

### Requirement: Read the llama web login

The llama Vault configuration SHALL grant members of `global_admins` read access to the web login and its version metadata through a dedicated reader group.

#### Scenario: Open the web login in Vault

- **WHEN** Vault evaluates a read of the llama web login data or version metadata for a member of `global_admins`
- **THEN** the login reader policy permits the read
- **AND** the policy grants access only to those two exact paths with only the read capability.
