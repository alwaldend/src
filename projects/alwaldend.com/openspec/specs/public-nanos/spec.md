# public-nanos Specification

## Purpose

The public website runs on a Nanos guest with persistent ACME storage and
redirects visitors to the canonical hostname.

## Requirements

### Requirement: Public production guest

The public website SHALL serve the production build on a Nanos VM with
independent persistent ACME storage and preserve canonical redirects.

#### Scenario: Follow an old URL

- **WHEN** a client uses HTTP or the www alias
- **THEN** a permanent redirect preserves the path and query on the HTTPS apex

#### Scenario: Replace the production boot image

- **WHEN** a new production image is activated
- **THEN** encrypted ACME state persists in Object Storage and DNS continues to use the reserved address
