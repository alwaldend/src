## 1. Browser and launch configuration

- [x] 1.1 Pin the current stable Linux archive with integrity and verify the Bazel-resolved executable version.
- [x] 1.2 Remove disabling flags from Draw.io and screenshots and verify both command E2Es and actual renderer sandbox state.
- [x] 1.3 Correct current documentation and the browser video example; validate the packaged skill and offline evaluation configuration.

## 2. Integration and delivery

- [x] 2.1 Run the shared browser consumers' tests and inspect representative SVG/PNG artifacts for rendering regressions.
- [x] 2.2 Validate OpenSpec, formatting, repository quality, and affected-target semantic lint on the prepared candidate; record results.
- [x] 2.3 Publish the task-owned commit and pull request through the repository delivery workflow and verify publication.

## Archive review

Chromium headless has an integrity pin and the Draw.io and screenshot runners
preserve sandboxing and local request isolation.
