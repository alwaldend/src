---
title: Static site
date: 2026-12-15
description: Vault provisioning identity for static site hosting in Yandex Cloud
---

This project defines the [Vault AppRole](approle/README.md) and AL configuration
for managing static site infrastructure in Yandex Cloud.

The planned Caddy unikernel will read website files from a private Object
Storage bucket and keep ACME state in a separate private bucket. This project
does not yet define the buckets, service account or unikernel.

## Administration

The Caddy admin API must require mutual TLS (mTLS) on every route.
Only authorized management clients with a valid certificate from the
designated client CA may use it. Disable any unauthenticated admin listener.
Public website requests must remain separate and require no client certificate.

## Runtime storage access

Attach a dedicated service account to the VM. Give it read-only access to
site content and permission to list, read, write and delete objects in the
ACME bucket. The Vault AppRole stays with the provisioning tools.

Use these [Yandex Cloud metadata options](https://yandex.cloud/en/docs/compute/api-ref/Instance/create#yandex.cloud.compute.v1.MetadataOptions)
to enable IMDSv2 and temporary STS credentials while disabling IMDSv1.

```hcl
metadata_options {
  aws_v2_http_endpoint = 1
  aws_v2_http_token    = 1
  aws_v1_http_endpoint = 2
  aws_v1_http_token    = 2
}
```

Both S3 clients should fetch temporary credentials from VM metadata and
refresh them automatically. This avoids static keys, credential injection
at boot and a second disk.

Before deployment, verify that both clients can access their buckets after
the initial credentials expire and that Caddy recovers its ACME state after
a Nanos guest restart.
