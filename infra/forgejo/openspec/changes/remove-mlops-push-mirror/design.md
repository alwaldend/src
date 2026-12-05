## Context

Terraform stores the Forgejo source and Vault record selectors for the
Module 3 mirror. The removal hook reads the destination URL from that record.

## Decisions

Remove the catalog key and use the owning Terraform root. The destroy hook
checks the configured destination before deleting the matching Forgejo entry.
Keep the Vault record available for the hook so it can resolve that destination.

## Migration Plan

Review the interactive plan for a single destroy of
`alwaldend/src:gitlab_mlops_module_3`. Verify the hook completes and the
follow-up plan reports no changes.
