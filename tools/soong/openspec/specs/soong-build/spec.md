# soong-build Specification

## Purpose

Bazel runs Soong against a locked Android source tree with explicit product
settings, bootstrap tools and build goals.

## Requirements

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

### Requirement: Incremental development builds

The default worker SHALL preserve compatible Soong intermediates between requests and keep each request's declared artifacts independent. The clean override SHALL use a fresh output directory.

#### Scenario: Source edit

- **WHEN** another request uses the same configuration after editing a source
- **THEN** the driver can reuse intermediates and SHALL export the same result as a clean build for those inputs

#### Scenario: Retry a failed command

- **WHEN** a driver exits unsuccessfully and a compatible request retries after a source patch
- **THEN** the worker keeps intermediate files, exports nothing from the failed command and clears declared artifacts before retrying

#### Scenario: Manifest edit

- **WHEN** the pinned Android manifest changes
- **THEN** the action reruns with compatible intermediates available to Soong and Ninja

#### Scenario: Scheduling changes

- **WHEN** a caller changes only the driver job count
- **THEN** the driver receives the requested parallelism and retains compatible intermediates

#### Scenario: Incompatible state

- **WHEN** the product, launcher or declared host tools change
- **THEN** the next build starts without the previous intermediates

#### Scenario: Persistent state directory

- **WHEN** another worker uses the same explicit state directory and compatible inputs after a restart
- **THEN** it reuses private intermediates and clears the requested artifacts before running the driver
- **AND** concurrent writers cannot share the same output directory

### Requirement: Linux bootstrap tools

The bootstrap target SHALL provide the Linux commands used by the GrapheneOS shell and Microfactory bootstrap as explicit tool inputs.

#### Scenario: Private command search path

- **WHEN** a caller supplies the bootstrap target with a custom tool
- **THEN** the driver can run both sets of commands without inheriting the host PATH

### Requirement: Bootstrap host commands

The bootstrap action SHALL build the requested Go packages with the checkout's Microfactory library and publish their executables.

#### Scenario: Bootstrap without a product

- **WHEN** a caller supplies a map of command names to Go packages
- **THEN** the launcher builds each command without invoking the platform driver

### Requirement: Build the Blueprint primary builder

The Blueprint action SHALL run the checkout's Go compiler and Ninja with a private output directory and export soong_build.

#### Scenario: Standalone bootstrap

- **WHEN** the action receives the Android build definitions and their sources
- **THEN** it generates bootstrap.ninja and compiles the primary builder without executing a product build

### Requirement: Product graph export

The graph action SHALL stop before executing product build edges and publish the generated Ninja files for inspection.

#### Scenario: Worker-independent inspection

- **WHEN** a graph is exported from a private output directory
- **THEN** its included Ninja files resolve from the published graph directory

### Requirement: Product tool selection

Product and graph actions SHALL use the checkout's Ninja and local Go toolchain.

#### Scenario: Explicit product build

- **WHEN** a caller requests image goals
- **THEN** the driver selects Ninja and ignores enclosing Go workspaces and toolchain downloads

### Requirement: Locked source trees

The launcher SHALL support the immutable checkout exported by a verified Repo repository.

#### Scenario: Locked tree with recursive symlinks

- **WHEN** a caller supplies the repository manifest
- **THEN** the action tracks that lock and opens the adjacent checkout without recursive Bazel source discovery
