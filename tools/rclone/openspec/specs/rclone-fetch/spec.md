# rclone-fetch Specification

## Purpose

Bazel fetches individual repository assets through rclone on demand and
verifies each digest before exposing the file.

## Requirements

### Requirement: Fetch one verified asset on demand

The extension SHALL expose each asset at its existing //file label and verify
its SHA-256 before making it available to consumers.

#### Scenario: Cold fetch

- **WHEN** a requested digest is missing from the cache
- **THEN** the repository rule fetches the key with the pinned rclone client and host configuration
- **AND** different bytes fail the build

#### Scenario: Reuse cached bytes

- **WHEN** the requested digest is cached
- **THEN** the rule needs neither a mount nor a working remote

#### Scenario: Publish a replacement

- **WHEN** a project publishes a new revision
- **THEN** the command prints the checkout-relative path and SHA-256 SRI after success

#### Scenario: Update an existing asset

- **WHEN** a caller changes only the integrity value for a logical path
- **THEN** the extension derives the new immutable object key using the same SRI directory as the uploader

#### Scenario: Represent the digest in storage

- **WHEN** an asset is declared with a checkout-relative path and SHA-256 SRI
- **THEN** Bazel verifies the standard integrity value
- **AND** the bucket key is src/<path>/<sha256-prefixed unpadded Base64URL digest>/<basename>

#### Scenario: Declare multiple assets

- **WHEN** a root module supplies a JSON manifest with an integrity object keyed by relative path
- **THEN** the extension validates each digest and resolves paths under the manifest package
- **AND** selecting one file does not download the remaining assets
