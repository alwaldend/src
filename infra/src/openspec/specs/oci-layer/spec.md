# oci-layer Specification

## Purpose

Provide one Bazel interface for packaging files into OCI layers with a predictable compression format.

## Requirements

### Requirement: Select OCI layer compression

The shared `oci_layer` macro SHALL package the requested files and attributes with Zstandard compression by default. It SHALL accept explicit `gzip` and `none` modes and reject unsupported formats.

#### Scenario: Package a default layer

- **WHEN** a caller omits compression
- **THEN** the resulting Zstandard archive contains the requested tar entries

#### Scenario: Select another format

- **WHEN** a caller requests gzip or uncompressed output
- **THEN** the resulting gzip or plain tar archive contains the same requested files and attributes
