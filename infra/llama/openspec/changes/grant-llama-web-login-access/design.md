## Decisions

Attach an exact-path KV v2 read policy to a component-owned Vault identity group. Add `global_admins` as its sole member group so access follows the existing administrator membership. The policy covers the web login's data and version metadata.
