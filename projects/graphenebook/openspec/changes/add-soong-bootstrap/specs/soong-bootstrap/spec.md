## Purpose

GrapheneBook can verify the host tools needed to start its Android build.

## ADDED Requirements

### Requirement: Build release host commands

The bootstrap target SHALL produce soong_ui, mk2rbc, rbcrun and release-config from the locked GrapheneOS checkout with its Go compiler.

#### Scenario: Explicit bootstrap

- **WHEN** a developer requests the bootstrap target on Linux x86-64
- **THEN** all four commands are executable without starting a platform build

#### Scenario: Ordinary tests

- **WHEN** a developer runs wildcard tests for GrapheneBook
- **THEN** the bootstrap smoke test does not trigger an Android checkout
