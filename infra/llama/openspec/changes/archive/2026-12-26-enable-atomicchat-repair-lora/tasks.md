## 1. Runtime configuration

- [x] 1.1 Pin and configure the matching adapter with startup verification and recovery.
- [x] 1.2 Verify the live adapter, context, vision, UI, chat and repeat deployment.

## Current behavior at archive

The worker verifies SHA-256 before startup. model.tf selects a single repair
adapter for AtomicChat Qwen4 and the fixtures check other profiles.
