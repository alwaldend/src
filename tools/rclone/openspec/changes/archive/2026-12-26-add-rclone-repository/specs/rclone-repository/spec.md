## Purpose

Transfer declared objects between Bazel and an existing rclone remote.

## ADDED Requirements

### Requirement: Fetch declared objects

The documented Bazel repository rule SHALL expose each requested object as a file target and
verify its SHA-256 using Bazel. Reads SHALL use only the mounted filesystem
or cache and SHALL NOT launch rclone or require storage credentials.

#### Scenario: Matching object

- **WHEN** a consumer builds a named download
- **THEN** it receives the declared object's verified bytes

#### Scenario: Changed object

- **WHEN** the mount supplies bytes that differ from the pin
- **THEN** fetching the repository fails

#### Scenario: No mount present

- **WHEN** a build has no dependencies on mounted inputs
- **THEN** the build succeeds without a mount or credentials

### Requirement: Publish declared files explicitly

Each consuming BUILD package SHALL opt into publication with an upload
macro specifying a remote and path without embedding credentials.

#### Scenario: Keep uploads local to the package

- **WHEN** a package declares an upload for its private output
- **THEN** it can run the upload from that package
- **AND** publication requires no download repository

#### Scenario: First publication

- **WHEN** an operator runs an upload before any object exists
- **THEN** the target copies the declared file to its configured key
- **AND** no download needs to succeed first

#### Scenario: Build only

- **WHEN** a consumer builds the upload target
- **THEN** no object is written

#### Scenario: Inject the writer at runtime

- **WHEN** an authorized user runs a repository upload without a local rclone configuration
- **THEN** AL SHALL inject a temporary remote configuration and writer credentials through the publishing project’s Vault AppRole
- **AND** building the target SHALL require neither the mount nor storage credentials

#### Scenario: Missing project configuration

- **WHEN** a package omits the AL configuration or supplies an empty list
- **THEN** the declaration SHALL fail without selecting a shared writer or ambient credentials

### Requirement: Mirror the repository tree

Repository bucket uploads SHALL use `src/` followed by the declaring Bazel
package and a relative file path. Other rclone destinations SHALL retain
their caller-supplied paths.

#### Scenario: Project-owned object

- **WHEN** a target in `//projects/example` publishes `v1/example.txt`
- **THEN** its key is `src/projects/example/v1/example.txt/example.<sha256>.txt` regardless of the AppRole name

#### Scenario: Update nested content

- **WHEN** a project publishes `nested/file.bin` with different bytes
- **THEN** the destination SHALL end in `nested/file.bin/file.<sha256>.bin`
- **AND** earlier keys SHALL remain unchanged

### Requirement: Publish local files

Each writer package SHALL offer an explicit upload command bound to its own
AppRole. A build alone SHALL NOT authenticate or transfer files.

#### Scenario: Publish an edited file

- **WHEN** a user runs the target with a local file and optional relative path
- **THEN** the command SHALL publish a snapshot under the package prefix using the supplied path or the local basename
- **AND** it SHALL print the SHA-256 and mounted URL only after success

#### Scenario: Reject invalid input

- **WHEN** the logical path contains traversal or empty components
- **THEN** the command SHALL fail before starting rclone
