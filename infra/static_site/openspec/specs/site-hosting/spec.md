# site-hosting Specification

## Purpose

Serve the production website from a private object store in Yandex Cloud.

## Requirements

### Requirement: Single-instance group

The project SHALL define a fixed group of one instance with an
explicit boot image and a dedicated runtime identity using IAM tokens.

#### Scenario: Activate the site

- **WHEN** the Yandex root is planned with a ready site image ID
- **THEN** the group requests one guest and no autoscaling
- **AND** the template uses one boot disk, a reserved public IPv4 address and only GCE-compatible metadata
- **AND** the group controller and guest use separate identities

#### Scenario: Unresponsive guest

- **WHEN** a running instance repeatedly fails TCP checks on port 443
- **THEN** the group detects the outage independently of the VM's power state

#### Scenario: Reject an unsuitable boot image

- **WHEN** the selected image is unavailable, belongs to another folder or falls outside the `static-site` family
- **THEN** the group plan fails before deploying the image

### Requirement: Private storage

The project SHALL expose private `content`, `state` and `config` buckets.
The state bucket SHALL hold ACME data. The config bucket SHALL retain
versions of server configuration. Each SHALL use its own KMS key.
Website files SHALL remain readable without KMS access.

#### Scenario: Access buckets from the guest

- **WHEN** the guest uses its runtime identity
- **THEN** it can read and list site files and cannot change them
- **AND** it can list, read, write and delete objects in the state bucket
- **AND** it can list, read and decrypt configuration but cannot write or delete it
- **AND** content reads require no KMS key
- **AND** state and config writes use default encryption and the guest can encrypt and decrypt with the ACME key

#### Scenario: Retire the unused ACME bucket

- **WHEN** the empty ACME bucket and its guest grant are removed
- **THEN** the content bucket, its read-only grant and the ACME key retain their identities
- **AND** the instance group can remain unchanged

### Requirement: Configuration publication

A dedicated target SHALL publish the checked-in startup configuration to
the private config bucket without changing the image, content or ACME state.

#### Scenario: Publish the startup document

- **WHEN** an operator runs the configuration publisher
- **THEN** rclone copies the checked-in file to `config.json` at the config bucket root
- **AND** the guest can load the published hostnames and cache limits on startup

#### Scenario: Publish rendered files

- **WHEN** an operator selects a configured hostname and rendered directory
- **THEN** the site target publishes a release to the content bucket for that host alone
- **AND** the guest picks up a valid release independently of the startup document

### Requirement: Direct public routing

Hosting SHALL publish a single reserved IPv4 address in the public origin
zone independently of running instances.

#### Scenario: Serve through an instance

- **WHEN** the group template is planned
- **THEN** the instance uses the address published at the origin apex
- **AND** the firewall admits only TCP ports 80 and 443
- **AND** the template has no DNS registration and no load balancer

#### Scenario: Prepare the address before a boot image exists

- **WHEN** the address and origin record are provisioned independently
- **THEN** no group update or boot image is required
- **AND** the origin A record persists while there are no VMs

#### Scenario: Avoid errors in DNS registration

- **WHEN** the selected origin zone is private
- **THEN** the plan fails before creating a VM
