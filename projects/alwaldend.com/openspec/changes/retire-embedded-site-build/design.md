## Context

The website used separate OPS profiles for three hypervisors.

## Goals / Non-Goals

Remove the embedded server build. Preserve content publication and
the Terraform definitions of existing deployments.

## Decisions

Remove the disk builders and obsolete copy command. Keep both private
addresses in Terraform and preserve the production origin record.

## Risks / Trade-offs

The new server expects private buckets and IMDSv2. It cannot replace
a legacy guest in place. Keep existing image pins until a separate migration.
