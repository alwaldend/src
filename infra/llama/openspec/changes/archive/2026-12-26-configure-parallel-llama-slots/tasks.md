## 1. Runtime concurrency

- [x] 1.1 Check the current slot count and context against the requested capacity.
- [x] 1.2 Configure and verify the slot count and per-slot context with rollback.
- [x] 1.3 Validate concurrent requests and the local Codex profile.

## Current behavior at archive

model.tf allocates two 262144-token slots by default and honors profile
overrides. The Ubuntu worker replaced Ansible rollback.
