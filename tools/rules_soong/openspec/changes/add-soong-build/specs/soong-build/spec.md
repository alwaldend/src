## ADDED Requirements

### Requirement: Controlled platform build

The rule SHALL run Soong from the Android source root with explicit product, release, variant, build identity, tools and goals.

#### Scenario: Selected artifact

- **WHEN** Soong produces requested files and intermediate files
- **THEN** only the requested files are exposed as Bazel outputs

#### Scenario: Missing artifact

- **WHEN** a requested artifact is absent after a successful command
- **THEN** the action fails

#### Scenario: Build failure

- **WHEN** Soong exits unsuccessfully
- **THEN** the action fails even if the requested artifacts exist
