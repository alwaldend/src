# Explicit tool installation

## Purpose

Record AL's explicit source-built installation boundary after removal of the
private executable cache.

## Requirements

### Requirement: Use explicit source-built installation

AL SHALL be built by Bazel and installed only through an explicitly requested
installation target. It SHALL NOT expose `al tool` or maintain a private executable
cache. Updating source SHALL NOT change an installed executable automatically.

#### Scenario: Update an installed command

- **WHEN** an operator requests the repository's AL install target
- **THEN** the installer atomically copies the current source-built executable.

#### Scenario: Invoke the removed tool subcommand

- **WHEN** a caller invokes `al tool`
- **THEN** AL reports usage failure without inspecting a tool cache.

### Requirement: Explicit standalone tool installation

Repository tools formerly cached by AL SHALL expose ordinary local build and
explicit installation targets. Installation SHALL copy a standalone executable
atomically to the user's local binary directory, with an explicit directory
override for isolated use. A failed source read SHALL preserve the previous
installation. No private executable cache, download target or selection flag
SHALL be required.

#### Scenario: Install and replace a tool

- **WHEN** the install target runs successfully
- **THEN** the destination contains the current executable with mode 0755 and
  can run independently of Bazel outputs.

#### Scenario: Failed update

- **WHEN** a source executable cannot be read
- **THEN** installation fails and the previous installed executable remains.
