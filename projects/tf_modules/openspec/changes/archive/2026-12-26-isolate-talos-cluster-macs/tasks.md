## 1. Review corrections

- [x] 1.1 Check two network identities for the same hostname and fix the collision.
- [x] 1.2 Include both example YAML files at their linked documentation paths.

## Verification

The two test clusters initially produced the same MAC. All ten Terraform
scenarios pass with distinct VM addresses that match their network seeds.
The Bazel documentation target now includes both examples with paths
relative to the module package.
