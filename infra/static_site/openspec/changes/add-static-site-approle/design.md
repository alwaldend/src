## Context

Yandex Cloud folder provisioning discovers members of the Vault `approles` group.

## Goals / Non-Goals

Provide a project identity and AL configuration. The server, buckets, credentials
and compute resources are outside this change.

## Decisions

Use the shared AppRole module and its default folder policy. Keep bootstrap
state under the Vault administrative identity so it can create the new role.
Use the component identity for subsequent project commands.
The public server has no administrative listener.

Use Yandex Cloud's AWS-compatible IMDSv2 endpoint for all three buckets.
The Go SDK refreshes temporary credentials for site reads, configuration
and ACME storage.

## Risks / Trade-offs

The shared identity lookup requires the standalone root to be applied first.
Group membership also grants the shared Terraform token and PKI policies.

The guest's compatibility with Yandex IMDSv2 on Nanos remains untested.
Test a site read and an ACME storage write after the first credentials
expire, then restart the guest and verify reuse of the stored certificate.
