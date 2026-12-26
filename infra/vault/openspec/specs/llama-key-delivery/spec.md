# llama-key-delivery Specification

## Purpose

Vault limits the Vast.ai team's management of llama rental credentials to the
designated key entry.

## Requirements

### Requirement: Llama key delivery

The team AppRole SHALL have lifecycle access to the exact llama rental key entry.

#### Scenario: Use managed key delivery

- **WHEN** the team role delivers or removes the llama rental key
- **THEN** Vault authorizes the operation on the dedicated entry.
