## 1. Operator ingress

- [x] 1.1 Test two releases, cluster scope and matching token references.
- [x] 1.2 Verify the packaged chart, Vault configuration and workload references.

Helm lint and the packaged render test passed, including alternate names,
namespaces and existing account selection. All eight rendered resources
use the shared labels. Rule comparison preserved permissions with the
renamed account. Both Terraform roots validated offline.
