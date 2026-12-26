# dev1-file-transfer Specification

## Purpose

Make certificate-authenticated file transfers to the development workstation
available through Bazel.

## Requirements

### Requirement: Certificate-authenticated file transfers to dev1

SCP and rsync targets SHALL support copying a caller-selected file to dev1
using an ephemeral Vault-signed client identity and the pinned dev1 host key.

#### Scenario: Upload a file

- **WHEN** the caller runs either target with a local source and a `dev1:` destination
- **THEN** the client transfers the file over SSH using the generated certificate

#### Scenario: Unexpected server key

- **WHEN** the server presents a key that differs from the dev1 pin
- **THEN** the SSH client rejects the connection
