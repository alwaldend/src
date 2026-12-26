# static-site-image Specification

## Purpose

Produce a single-disk Go server guest for the static site.

## Requirements

### Requirement: Build the boot disk locally

The project SHALL build a Linux amd64 Go server executable and package it
with Nanos and public trust roots for use by the image publisher.

#### Scenario: Build without cloud credentials

- **WHEN** an operator builds the disk with `bazel build`
- **THEN** a sandboxed action produces the disk and checksum without network access
- **AND** a separate test boots a snapshot of that disk with virtio devices
- **AND** the build embeds no credentials, site content or ACME state
- **AND** the build neither publishes the disk nor deploys a VM

#### Scenario: Package a different guest

- **WHEN** a caller supplies a guest binary and profile to `ops_image`
- **THEN** the rule produces a QCOW2 disk and matching checksum without requiring a site-specific image name

### Requirement: Bootstrap from private storage

The guest SHALL fetch configuration from the private config bucket at
startup and use temporary VM credentials for all three buckets.

#### Scenario: Start the server

- **WHEN** the guest receives a valid site configuration
- **THEN** the server can serve objects from the content bucket
- **AND** its certificate storage uses the state bucket
- **AND** the server exposes no administration endpoint

#### Scenario: Configuration unavailable or invalid

- **WHEN** the guest cannot load a valid configuration
- **THEN** it serves no site or administrative endpoint
- **AND** it logs no credentials or configuration contents

### Requirement: Independent site releases

The server SHALL route only configured hostnames and resolve each site's
content below its own active release in the private content bucket.

#### Scenario: Publish or roll back one site

- **WHEN** a publisher switches one site's `current.json` to a release with a readable index
- **THEN** the server selects that release on its next successful check without restarting
- **AND** other sites keep their own releases
- **AND** the guest never writes site data

#### Scenario: Unavailable release

- **WHEN** a site's pointer is unavailable or invalid or its target has no readable index
- **THEN** that site keeps its last verified release or returns 503 if none is available
- **AND** requests cannot fall back to another site's objects or bucket-level files

### Requirement: Bounded site content cache

The guest SHALL reuse complete small files within a configured in-memory budget
and isolate cached objects by hostname, release and path.

#### Scenario: Serve a cached file

- **WHEN** another GET or HEAD requests the same immutable object
- **THEN** the guest can answer from memory with the object's response headers
- **AND** a new release at the same path bypasses the previous release's entry
- **AND** large objects stream directly and failed responses are never retained

#### Scenario: Configure the shared cache

- **WHEN** a publisher configures a cache in `config.json`
- **THEN** the guest applies the total bytes, per-file bytes and entry limits across sites
- **AND** invalid limits prevent startup and omitting the cache disables file caching

### Requirement: Canonical website aliases

The guest SHALL allow TLS for configured aliases and redirect them to
a configured content host without loading an independent release.

#### Scenario: An alias is requested

- **WHEN** a client visits a configured alias over HTTP or HTTPS
- **THEN** the response permanently redirects to the HTTPS site with the same escaped path and query

#### Scenario: Reject invalid redirect configuration

- **WHEN** a redirect has an invalid or duplicate hostname or targets anything other than a configured content host
- **THEN** the guest rejects the startup document
