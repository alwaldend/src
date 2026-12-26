## 1. Support single-node Talos

- [x] 1.1 Test actual generated scheduling settings, caller precedence and invalid inventories offline.
- [x] 1.2 Implement opt-in scheduling and document a single-node example and recovery considerations.
- [x] 1.3 Verify the module, default behavior and packaged configuration.

## Evidence

The module's Bazel tests passed formatting, validation and 14 Terraform
cases. The pinned Talos provider generated the machine configuration
locally. The tests verified both scheduling modes, preserved labels,
caller override precedence and rejection of an extra worker. Infrastructure
calls were mocked.
