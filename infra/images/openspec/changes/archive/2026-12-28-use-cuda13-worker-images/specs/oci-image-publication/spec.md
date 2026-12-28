## ADDED Requirements

### Requirement: Compress worker layers by default

Shared worker packaging SHALL default to Zstandard compression for newly assembled worker layers and preserve imported base layers.

#### Scenario: Build a worker with default compression

- **WHEN** a worker packages its own files with default compression
- **THEN** the worker manifest SHALL describe those layers as Zstandard and their uncompressed digests SHALL match the tar payloads
