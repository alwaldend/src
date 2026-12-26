## Context

AL normally stops its child before stopping plugins. The Terraform plugin drains its loopback HTTP listener before releasing its Vault credentials.

## Decisions

Write a unique backend identifier alongside Terraform lock metadata in the same version-checked Vault write. Track whether acquisition was attempted so shutdown can check ownership even when Terraform did not receive a response. After a successful HTTP drain, read the current lock and clear it only if the identifier matches. Use the record's observed version for the clearing write so a concurrent replacement survives. Report cleanup errors through the plugin lifecycle.

## Risks and Trade-offs

Cleanup requires an orderly shutdown with a successful HTTP drain and Vault access within the shutdown deadline. A forced process kill, an incomplete drain, or an unavailable Vault can leave a lock for operator recovery.
