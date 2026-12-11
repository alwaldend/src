## Purpose

Publish shared Fedora Cloud and Talos NoCloud templates to XCP-ng using
separate Packer configurations and the Vates XenServer plugin.

## ADDED Requirements

### Requirement: Deploy a selected XCP-ng image

The Images project SHALL provide a distinct Packer template and Bazel deploy
target for Fedora Cloud and Talos NoCloud. Each target SHALL use the native
Vates XenServer plugin to create the corresponding XCP-ng template.

#### Scenario: An operator chooses a shared image

- **WHEN** an operator explicitly invokes one of the deploy targets with the required settings
- **THEN** Packer runs the image's own configuration with the Vates XenServer plugin
- **AND** a successful build leaves the corresponding template in the XCP-ng pool
