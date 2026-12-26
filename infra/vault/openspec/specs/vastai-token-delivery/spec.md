# vastai-token-delivery Specification

## Purpose

The Vast.ai infrastructure identity delivers a team token to the recipient's
designated Vault entry using its own credentials.

## Requirements

### Requirement: Team-owned token delivery

The Vast.ai team writer SHALL use its own identity to manage the
image-generation rental key in the eligible component AppRole's namespace.
Delivery SHALL grant data lifecycle access and metadata read and deletion
on the exact key entry.

#### Scenario: Manage the image-generation key

- **WHEN** the image-generation AppRole is a direct rental group member
- **THEN** the writer can deliver its key without authenticating as the recipient
- **AND** that delivery policy grants no access to the web login, component state or a personal secret
