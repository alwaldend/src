## ADDED Requirements

### Requirement: Stable repository identity

The F-Droid component SHALL store the signing keystore and its password together in Vault and use the same identity across releases.

#### Scenario: First initialization

- **WHEN** an authorized publisher initializes an empty repository key entry
- **THEN** the command SHALL write a new signing identity to that entry

#### Scenario: Existing identity

- **WHEN** an authorized publisher initializes an entry that already has a signing identity
- **THEN** Vault SHALL preserve the existing identity

### Requirement: Sign the repository index on the publishing machine

The F-Droid component SHALL generate and sign its repository index locally from signed release APKs.

#### Scenario: Repository update

- **WHEN** an authorized publisher signs an F-Droid staging directory with a valid configuration and signed release APKs
- **THEN** the command SHALL produce the signed repository index using the Vault-backed identity
- **AND** the signing key SHALL remain outside the public repository files

### Requirement: Track repository inputs and regenerate the public index

The F-Droid component SHALL track repository metadata, Bazel app targets,
and the Hugo app catalog in Git. The signing target SHALL generate the v2
client index as a deployment output.

#### Scenario: Initial catalog

- **WHEN** there are no released APKs
- **THEN** the client index SHALL contain no installable versions
- **AND** the Hugo catalog SHALL still link to the Android project pages

#### Scenario: Repository release

- **WHEN** the publisher prepares a production APK update
- **THEN** new APKs SHALL use the selected weekly release branch version
- **AND** the published v2 index SHALL be authenticated by the published signed entry point

### Requirement: Prepare and sign a repository in one command

The signing target SHALL accept explicit local replacements and a new output
directory. It SHALL fetch the deployed repository using the configured URL
by default and allow publishers to disable the fetch. It SHALL stage repository
configuration, metadata, and the icon built from the shared monogram, then
produce the signed public `repo/` tree for a changed release.

#### Scenario: Sign release APKs

- **WHEN** the publisher invokes the signing target with valid inputs
- **THEN** the output contains each configured app, using its selected local APK or APKs authenticated by the deployed index
- **AND** input files, private configuration, and keystore files stay outside the publication output

#### Scenario: Compare a candidate with the deployed repository

- **WHEN** the publisher signs an update using the deployed index
- **THEN** a replacement must have a higher version code or be identical to the published APK at that code
- **AND** identical repository metadata and releases leave the output directory absent

#### Scenario: Build without a deployed repository

- **WHEN** the publisher disables fetching the deployed repository
- **THEN** every selected app must have a local signed APK

#### Scenario: Reject an incomplete release

- **WHEN** F-Droid rejects a supplied APK or the destination already exists
- **THEN** signing fails without replacing the destination
