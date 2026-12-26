## 1. Install workload controllers

- [x] 1.1 Wire the third-party mirror inventories into the two Terraform Helm releases.
- [x] 1.2 Validate Terraform and render both charts with pinned Forgejo images.

## Current behavior at archive

tf/controllers.tf still installs the mirrored charts but exposes Traefik HTTPS
via a worker NodePort with local traffic policy.
