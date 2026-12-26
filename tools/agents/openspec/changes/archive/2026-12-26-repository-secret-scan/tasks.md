## 1. Skill and discovery

- [x] 1.1 Add the scan procedure and evaluation assets; verify skill-library validation and offline eval configuration loading.
- [x] 1.2 Register discovery and policy routing; regenerate links and verify the exact-state discovery test.

## 2. Integration

- [x] 2.1 Run the updated scanner and retain inspectable original local output plus a finding summary with revision and coverage limits.
- [x] 2.2 Validate OpenSpec, formatting, repository quality, and affected-target semantic lint before delivery.

## 3. Scan-only policy and module clarification

- [x] 3.1 Update scan guidance for original JSON events and exact detector/path/commit/line allowlisting; validate its offline evaluation configuration.
- [x] 3.2 Clarify first-party nested-module dependency policy in AGENTS.md and both owning skills; validate their offline configurations and representative module integration.

## 4. Native inline ignores

- [x] 4.1 Prefer same-line native ignore comments with reasons for reviewed current synthetic fixtures, retain exact historical entries, and document explicit ignored-line inspection; validate skill packaging and offline configuration.

## Current behavior at archive

The secret-scan skill disables credential verification and reports suppression
counts. Aligned the scenario with this behavior and preserved nested module
guidance.
