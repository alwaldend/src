## 1. External Secrets integration

- [x] 1.1 Expose and document the policy name.
- [x] 1.2 Validate the module through the Flux consumer.

## Verification

The mock Vault plan failed before the role existed and passed with the policy output. The Flux role grants that policy alone without Vault's default policy.
