## Context

The pinned providers leave gaps in runner registration, signing keys, push
mirrors, OIDC configuration, and Xen Orchestra storage, identity, and
image-backed VM operations.

## Decisions

Use a typed module per operation, with read-only external lookups alongside
their related Xen Orchestra operation. Keep catalog and deployment values in
the callers. Each module packages its own executable and supplies the default
path. Move the runner registration executable and its isolated acceptance
test to the Forgejo tools project. Preserve resource instance keys,
replacement triggers, create and destroy behavior, and executable arguments.
Retain the push mirror executable path and environment in the same state
attributes so already-managed mirrors can still be removed.

## Migration Plan

Declare address moves in the consumer roots. Verify locally with packaged
Terraform and isolated services. Keep the moves until the owning live states
have been reconciled and the new addresses verified.
