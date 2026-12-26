## 1. Scoped NAS account access

- [x] 1.1 Grant NAS identity lookup and scoped account publication, reusing each AppRole's shared-read policy; inspect boundaries.
- [x] 1.2 Use XCP-ng's own NAS account without a cross-account Vault grant; keep administrator API credentials with the named NAS provisioning identity.
- [x] 1.3 Run formatting and provider validation and record source-only acceptance.

- [x] 1.4 Declare the two canonical NAS access groups and derive direct entity membership.

## Archive review

The NAS publisher targets per-AppRole records. TrueNAS consumes both Vault
groups and reserves FULL_ADMIN for administrator membership.
