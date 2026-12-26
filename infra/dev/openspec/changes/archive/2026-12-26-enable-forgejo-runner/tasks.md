## 1. Implementation

- [x] 1.1 Package secure1 SSH inspection and inspect its current service state.
- [x] 1.2 Route cached worker credentials through exact-path deployment access.
- [x] 1.3 Enable the existing role and provision runner build prerequisites.
- [x] 1.4 Document current CI activation and trust boundaries.

## 2. Verification and deployment

- [x] 2.1 Validate owner specifications, Ansible syntax, packaging and semantic lint.
- [x] 2.2 Apply the reviewed scoped Vault changes and secure1 runner deployment.
- [x] 2.3 Verify service health, identity, prerequisites and repeat deployment.
- [x] 2.4 Complete local review and repository quality checks for Forgejo PR delivery.

## Current behavior at archive

The secure1 play enables the Forgejo role and its single host slot. The
rollout verified service health and an unchanged rerun, superseding the
host-only baseline.
