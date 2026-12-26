## 1. Retire provisioning access

- [x] 1.1 Remove the optional ingress inventory assignment and validate the root.
- [x] 1.2 Verify the guest removal, reconcile the grants and check post-deployment plans.

## Verification on 2026-12-26

After the guest was removed, Terraform changed one resource set in place.
It removed three inventory objects and retained the dedicated storage,
subject and quota. The staged follow-up plan showed no changes.

The target initially included three unrelated storage repositories through
the shared module. Those pending additions were temporarily excluded for the
scoped reconciliation. With normal discovery restored, the full plan proposes
three repositories and resource sets, 26 resource-set updates, 24 storage ACL
replacements and an OIDC helper replacement. No full apply was run.
