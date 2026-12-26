## 1. Rental preset

- [x] 1.1 Package structured model profiles and verify default selection,
      Kujira profile selection, and direct identifiers with offline Terraform tests.
- [x] 1.2 Document profile fields and verify lifecycle targets include the
      deployment configuration.

The offline Terraform tests cover the configured default, the named Kujira
profile, and direct Hugging Face identifiers. The plan, rent, refresh, and
release runfiles manifests each include `infra/llama/deployment.json`.

## Archive review

The Kujira profile and select_kujira_model_profile fixture resolve UD-Q4_K_M
and exercise the named and direct model selection paths.
