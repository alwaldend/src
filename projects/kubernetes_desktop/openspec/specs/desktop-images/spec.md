# desktop-images Specification

## Purpose

Provide independently usable GNOME and Firefox images for the local Talos desktop.

## Requirements

### Requirement: Desktop OCI images

Bazel SHALL build the two OCI image layouts from declared inputs, sharing a runtime layer.

#### Scenario: Build the images

- **WHEN** a developer builds the GNOME and Firefox image targets
- **THEN** each output is a single-platform OCI layout built without a host container engine
- **AND** application-specific files stay in independent layers

### Requirement: Local image delivery

The cache target SHALL convert OCI layouts to the format served to the guest.

#### Scenario: Prepare the development overlay

- **WHEN** the developer builds the cache
- **THEN** each development image reference resolves to the corresponding OCI manifest digest
- **AND** the two images share common blobs

#### Scenario: Rebuild images during a session

- **WHEN** Firefox is installed but has not yet started and a different image is built
- **THEN** the running registry can still serve the original digest even if applying the update fails
- **AND** a successful deployment makes the new digest available before the application template changes
- **AND** guest shutdown removes the session cache

#### Scenario: Build during bootstrap

- **WHEN** another build changes the overlay before Kubernetes is ready
- **THEN** the guest applies the previously staged copy of the overlay
- **AND** staging rejects image pins that the session cache cannot serve
