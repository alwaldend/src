# android-graph Specification

## Purpose

GrapheneBook developers can inspect the generic and Cuttlefish desktop x86-64 build graphs before image compilation.

## Requirements

### Requirement: Product graph

GrapheneBook SHALL run Android product configuration and publish the combined Ninja graph with Soong shards and Kati files.

#### Scenario: Explicit graph build

- **WHEN** a developer requests the graph on Linux x86-64
- **THEN** the driver selects aosp_x86_64-trunk_staging-eng and skips final Ninja execution
- **AND** the published graph can be inspected without the original worker directory

### Requirement: Desktop product graph

GrapheneBook SHALL provide an inspectable graph of the x86-64 Cuttlefish
desktop product without executing the final image build.

#### Scenario: Check desktop partition rules

- **WHEN** a developer runs the desktop graph test
- **THEN** Ninja resolves the desktop image outputs and the vendor policy and fstab inputs
- **AND** a missing producer fails the test
