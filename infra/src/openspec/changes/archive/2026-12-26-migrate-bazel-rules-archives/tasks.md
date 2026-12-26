## 1. Migrate rulesets

- [x] 1.1 Verify the shared license move and affected root builds.
- [x] 1.2 Build and consume the new archives through a temporary registry.

- [x] 1.3 Consolidate all remaining modules and verify root resolution and CI
      target coverage.
- [x] 1.4 Verify the archive set and its registry module graph.
- [x] 1.5 Place root toolchain registrations in owning includes and verify
      production Hugo resolution.
- [x] 1.6 Build and test all first-party rulesets through root package labels
      and verify their standalone archive labels.
- [x] 1.7 Update repository skills for root-package development and standalone
      release verification.
- [x] 1.8 Remove nested workspace discovery from CI and verify one root build
      and test through the executable fixture.

## Current behavior at archive

Current release archive discovery uses release.MODULE.bazel. The shared action
executes one root launcher with build, test and semantic lint phases.
