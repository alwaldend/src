## ADDED Requirements

### Requirement: Opt-in GrapheneOS repositories

GrapheneBook SHALL keep both GrapheneOS source trees and their remote
manifests out of wildcard builds, tests and target-based fetches.

#### Scenario: Routine repository work

- **WHEN** a developer selects `//...` without an explicit Android target
- **THEN** GrapheneBook requests neither GrapheneOS checkout nor manifest
