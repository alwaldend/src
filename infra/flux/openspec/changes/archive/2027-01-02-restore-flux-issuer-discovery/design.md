## Context

Talos accepts anonymous requests on the two discovery paths when deployment targets exist. Kubernetes still checks authorization.

## Goals / Non-Goals

Allow targets to verify service account tokens. Keep the API firewall, Vault login and remote deployment identities unchanged.

## Decisions

Bind the anonymous user to Kubernetes' built-in issuer discovery role in the existing bootstrap. The role grants GET on discovery and signing key URLs only. Talos already controls whether those paths accept anonymous requests, so bootstrap needs no target list or conditional rendering.

## Risks / Trade-offs

Any client with network access to the private API can read those public documents while discovery is enabled. Verify that namespace listing still fails. Removing the binding revokes this access and prevents key refresh.
