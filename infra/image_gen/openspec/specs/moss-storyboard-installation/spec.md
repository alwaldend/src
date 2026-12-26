# moss-storyboard-installation Specification

## Purpose

Prepare a temporary installation for comparing the MOSS storyboard workflows.

## Requirements

### Requirement: Storyboard installation

The Heal profile SHALL install the edit adapter, selectable Heal, SFT and Base checkpoints, SFT pose adapter, pose collection and generated storyboard workflows.

#### Scenario: Install on a fresh instance

- **WHEN** the operator selects the Heal profile
- **THEN** the role stages all three checkpoints, both adapters and the reference and pose Apps with their required inputs
