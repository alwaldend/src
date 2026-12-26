## Implementation

- [x] 1.1 Add the opt-in reuse of the role's existing namespace policy for its members.
- [x] 1.2 Verify unchanged defaults, the authorized live user access, and checked delivery.
- [x] 1.3 Add list-only metadata ancestor navigation for opted-in members; verify the mount-root path walk and unchanged default component policy.

## Archive review

vault_approle/main.tf scopes member access to the namespace and grants
list-only ancestor navigation on opt-in.
