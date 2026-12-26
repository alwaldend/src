## 1. Group-based delivery

- [x] 1.1 Cover existing, changed and invalid membership with offline tests.
- [x] 1.2 Move AppRole ownership, derive exact permissions and preserve team addresses.
- [x] 1.3 Document state transfer and rollout order and validate offline.
- [x] 1.4 Package the membership module in `//infra/vastai/members` for both roots and the catalog fixture.
- [x] 1.5 Manage the rental group in the AppRole root and test its initial plan.
- [x] 1.6 Adopt existing Vault bindings, release shared ownership and migrate team addresses.
- [x] 1.7 Verify live ownership and remove temporary migration declarations.

## Verification

The original team root failed the member-address assertions. The updated
catalog fixture passed with existing, replacement and empty membership,
invalid identities and internal name collisions. Administrative mock tests
checked exact KV and membership policies. See the [deployment receipt](verification.md)
for the live state handoff and cleanup.

## Archive review

The member module derives destinations from direct group membership. Catalog
tests cover collisions and verification.md records the completed handoff.
