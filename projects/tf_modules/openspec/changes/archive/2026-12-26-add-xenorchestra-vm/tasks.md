## 1. Shared VM

- [x] 1.1 Exercise defaults, overrides and invalid ranges with a mock provider.
- [x] 1.2 Implement and document the module, then run offline tests.

## Verification

The mock plan initially failed on the missing VM resource. All seven cases in
`vm.tftest.hcl` now pass, along with format and validation checks. Tests use
the pinned schema and no live endpoint. Caller migration is separate.
