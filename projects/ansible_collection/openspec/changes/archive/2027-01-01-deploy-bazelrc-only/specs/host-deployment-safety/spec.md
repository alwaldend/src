## ADDED Requirements

### Requirement: Isolated Bazel configuration updates

The development role SHALL allow selection of only its account Bazel
configuration with the `bazelrc` tag.

#### Scenario: Update an account configuration

- **WHEN** an operator selects only `bazelrc`
- **THEN** the role copies the configured file without reinstalling Bazelisk or AL
