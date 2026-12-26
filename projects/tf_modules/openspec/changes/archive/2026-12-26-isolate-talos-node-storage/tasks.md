## 1. Node storage

- [x] 1.1 Test actual Talos volume selection, disk sizes and separation of the two roles.
- [x] 1.2 Provision through the shared seeded VM module and isolate logs from kubelet.
- [x] 1.3 Document capacity and accounting limits and verify the rebased PR offline.

## Verification

The original layout failed both the single and multi-control-plane cases.
All ten Talos scenarios now pass with local machine configuration generation
and mocked infrastructure. The tests verify disk capacities, system-disk
exclusion, dedicated volume selectors and growth. The shared VM tests and
documentation checks passed. No live guests were created or changed.
