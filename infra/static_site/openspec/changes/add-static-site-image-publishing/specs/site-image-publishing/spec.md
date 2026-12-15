## Purpose

Publish a prepared static site boot disk without changing the serving infrastructure.

## ADDED Requirements

### Requirement: Independent image staging

The site SHALL manage private, encrypted temporary image storage in a dedicated Terraform root.

#### Scenario: Prepare the transfer bucket

- **WHEN** an operator plans the image root in the site folder
- **THEN** it manages a private bucket and a dedicated KMS key in that folder
- **AND** default encryption covers uploads without client encryption headers
- **AND** the bucket cleans up completed and interrupted uploads
- **AND** it requires no running VM, site state, DNS state or disk file

### Requirement: Explicit publication

The site SHALL offer a separate command to register a prepared disk as a private Compute image.

#### Scenario: Publish a verified disk

- **WHEN** an operator supplies a disk to the publication command
- **THEN** it uses the site folder credentials from Vault and the same bucket as Terraform
- **AND** a successful import returns the ready image ID without updating any instance group
