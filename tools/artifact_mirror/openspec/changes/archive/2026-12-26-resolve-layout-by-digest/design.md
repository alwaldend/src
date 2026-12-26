## Context

The inventory already supplies the manifest digest.

## Decisions

Keep one digest and a list of fully qualified tags for each local release. Select the destination independently so each invocation needs credentials for only one registry.

Support Docker Hub writer credentials for local OCI layouts. Keep the existing Forgejo flow for upstream mirrors.

Use the same ORAS digest reference for preflight and copy. Keep staged upstream images addressed by tag.

## Risks / Trade-offs

A layout can contain multiple manifests. The inventory selects exactly one.
