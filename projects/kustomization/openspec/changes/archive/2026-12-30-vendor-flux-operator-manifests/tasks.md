## 1. Document vendoring

- [x] 1.1 Cover the updater, freshness suite and local base in the skill evaluation.
- [x] 1.2 Document the Flux Operator example and verify the guidance and evaluation inputs.

## Verification

The skill validator passed and all four evaluation cases parsed with requests
and assertions. The example matches the package's updater and local base.
Both tracked files matched their SHA-256 pins. Only `install.yaml` appears
in the Kustomization.
