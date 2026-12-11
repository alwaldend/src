## Purpose

Provide repeatable Packer commands using Bazel-declared tools, plugins, and templates.

## ADDED Requirements

### Requirement: Declared Packer invocation

The ruleset SHALL provide Bazel executable and test targets that invoke a
caller-selected Packer CLI with declared templates and supporting data. A target
MAY specify a template operand that follows configured and forwarded flags.

#### Scenario: Check a packaged template

- **WHEN** a caller tests a packaged Packer template
- **THEN** Packer runs in the staged template package and Bazel receives its exit status

#### Scenario: Recover a relative build output

- **WHEN** a caller runs an image build which writes a relative output
- **THEN** the executable reports the retained working directory containing the output

### Requirement: Pinned plugin acquisition

The Bzlmod extension SHALL fetch archives identified by a plugin source,
version, platform, HTTPS URL, and SHA-256 integrity pin. An archive repository
SHALL expose a `:plugin` target carrying the source address and binary.

#### Scenario: Select a repository plugin for the target platform

- **WHEN** a caller builds an existing XenServer or Yandex Cloud `:plugin` label on a supported platform
- **THEN** Bazel selects and verifies the archive for that platform

### Requirement: Local plugin installation

The ruleset SHALL make the plugins selected by the target available in an
invocation-specific Packer plugin directory using the declared binary files.

#### Scenario: Load a required plugin without a download

- **WHEN** validation requires a plugin supplied by a Bazel target
- **THEN** Packer can discover it without downloading a plugin or using the user's installed plugins
