# android-graph Specification

## Purpose

GrapheneBook developers can inspect the generic x86-64 Android build graph before image compilation.

## Requirements

### Requirement: Product graph

GrapheneBook SHALL run Android product configuration and publish the combined Ninja graph with Soong shards and Kati files.

#### Scenario: Explicit graph build

- **WHEN** a developer requests the graph on Linux x86-64
- **THEN** the driver selects aosp_x86_64-trunk_staging-eng and skips final Ninja execution
- **AND** the published graph can be inspected without the original worker directory
