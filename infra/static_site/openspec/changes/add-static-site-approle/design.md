## Context

Yandex Cloud folder provisioning discovers members of the Vault `approles` group.

## Goals / Non-Goals

Provide a project identity and AL configuration. Caddy, buckets, credentials
and compute resources are outside this change.

## Decisions

Use the shared AppRole module and its default folder policy. Keep bootstrap
state under the Vault administrative identity so it can create the new role.
Use the component identity for subsequent project commands.
Keep administrative traffic separate from public HTTPS. Require mutual TLS
for administration and leave no unauthenticated admin listener.

Use Yandex Cloud's AWS-compatible IMDSv2 endpoint for both buckets.
The website filesystem can use the AWS SDK default credential chain.
For ACME storage, select the MinIO IAM provider with `use_iam_provider true`
in `ss098/certmagic-s3`. Both clients must handle session tokens and refresh
temporary credentials without restarting Caddy.

## Risks / Trade-offs

The shared identity lookup requires the standalone root to be applied first.
Group membership also grants the shared Terraform token and PKI policies.

The clients' compatibility with Yandex IMDSv2 on Nanos remains untested.
Test a site read and an ACME storage write after the first credentials
expire, then restart the guest and verify reuse of the stored certificate.
