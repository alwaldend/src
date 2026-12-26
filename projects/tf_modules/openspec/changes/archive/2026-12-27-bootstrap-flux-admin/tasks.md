## 1. Configure and verify

- [x] 1.1 Add an explicit `flux_admin` opt-in that creates one inline ClusterRoleBinding on control planes.
- [x] 1.2 Test authentication alone, explicit admin access, withdrawal and disabled trust.

## Verification

The 24 offline Terraform tests passed with the real Talos configuration
renderer. The new cases check the complete binding, JWT claims, worker
configuration, return to the ordinary user and conflicting flags.
