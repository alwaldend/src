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

Use the GCE-compatible metadata endpoint to obtain an IAM token for the
attached service account. Send it as a bearer token for S3 requests and
refresh before expiry.

## Risks / Trade-offs

The shared identity lookup requires the standalone root to be applied first.
Group membership also grants the shared Terraform token and PKI policies.

Test a site read and an ACME storage write after the first credentials
expire, then restart the guest and verify reuse of the stored certificate.
