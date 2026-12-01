## 1. Inspect and report

- [ ] 1.1 Add the repository-local executable, offline inspect operation, and structured result format. Exercise active registrations, alias names, multiple toolchains, runtime files, and an unsupported publisher. Select one toolchain in a multi-tool lock and assert no requests for unselected toolchains.
- [ ] 1.2 Implement shfmt discovery, asset mapping, publication-time checks, and cache reuse. Use fixed release fixtures with stable, too-young and undated assets.

## 2. Update and verify

- [ ] 2.1 Read exact requests, verify the expected input digest and every platform, and stage all edits before replacing a lock. Preserve unrelated actions and records.
- [ ] 2.2 Invoke the public CLI directly and via the coordinator with the same inputs. Compare candidate locks byte for byte and validate selection and runtime behavior with the pinned Bazel rules.
- [ ] 2.3 Exercise missing/corrupt assets, insufficient age, stale input state, interruption, and rejection of an unsupported edit. Retain the report, resulting lock and verification output.
