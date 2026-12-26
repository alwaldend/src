## 1. Caller patches

- [x] 1.1 Exercise patch order, role isolation, node overrides and empty defaults with the local Talos provider.
- [x] 1.2 Replace templates with native patches and encode NoCloud networking.
- [x] 1.3 Document and verify caller-owned DNS and API policy alongside the storage and lifecycle tests.

## Verification

The original module required `api_allowed_cidrs` even with a caller
firewall patch. All nine offline Terraform scenarios now pass with real
Talos configuration generation. The tests read both example files, check
role isolation and node precedence, and match the volume selectors to VM
disk sizes. Talos can generate a default resolver document, so the test
checks the site resolver address. No live resources were changed.
