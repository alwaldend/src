## 1. Configure the rental

- [x] 1.1 Cover the new defaults and an explicit alternative in offline Terraform plans.
- [x] 1.2 Connect the size and zone inputs and document their lifetime.
- [x] 1.3 Verify the offline plans, disabled default and access restrictions.

## Verification

The default configuration test failed against the original fixed size and
zone. The updated provider mock, validation and format checks passed.
The mock plans cover the disabled default, SSH source validation, the
96-vCPU rental and an explicit 288-vCPU override. They do not test quota
availability or guest startup.
