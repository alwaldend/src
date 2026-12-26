## 1. Provider and adoption

- [x] 1.1 Verify the approved provider checksum and package independent Vault credentials and state.
- [x] 1.2 Match and import the existing pool, seven datasets, and Nextcloud lifecycle; verify a no-change live plan.

## 2. Simplification

- [x] 2.1 Inline the adopted settings in HCL, remove generic configuration and unused resources/tests, and verify all nine imported addresses are unchanged.
- [x] 2.2 Verify formatting, provider-schema validation, repository quality, semantic lint, and a no-change live plan for the simplified candidate.
- [x] 2.3 Define shared dataset settings once, retain only root overrides, and verify the live plan still reports no changes.

## Archive review

Direct HCL and separate service authentication preserve the imported pool,
seven datasets and Nextcloud metadata. Validation records a no-change plan.
