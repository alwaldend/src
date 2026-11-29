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

### Requirement: Retain the public index and app pages in source control

The F-Droid component SHALL track the generated v2 client index and the Hugo app catalog in Git.

#### Scenario: Initial catalog

- **WHEN** there are no released APKs
- **THEN** the client index SHALL contain no installable versions
- **AND** the Hugo catalog SHALL still link to the Android project pages

#### Scenario: Repository release

- **WHEN** a new index is generated and signed for publication
- **THEN** the tracked v2 index SHALL preserve the exact bytes authenticated by the signed entry point

### Requirement: Prepare and sign a repository in one command

The signing target SHALL accept a directory of release APKs and a new output
directory. It SHALL stage repository configuration, metadata, and the icon
built from the shared monogram, then produce the signed public `repo/` tree.

#### Scenario: Sign release APKs

- **WHEN** the publisher invokes the signing target with valid inputs
- **THEN** the output contains the signed repository and each supplied APK
- **AND** input files, private configuration, and keystore files stay outside the publication output

#### Scenario: Reject an incomplete release

- **WHEN** F-Droid rejects a supplied APK or the destination already exists
- **THEN** signing fails without replacing the destination
