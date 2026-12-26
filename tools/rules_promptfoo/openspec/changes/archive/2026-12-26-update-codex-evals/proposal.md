## Why

All six manual skill suites fail before their first model call. Offline
configuration checks accept a Codex SDK that Promptfoo rejects at runtime.

## What Changes

- Upgrade Promptfoo and its compatible Codex SDK and CLI together.
- Exercise provider startup without credentials in ordinary tests.
- Run the live suites with the local Codex login, including rubric grading.

## Capabilities

### Modified Capabilities

- `project-rules-promptfoo` gains an offline check of SDK and CLI integration.

## Impact

The pinned JavaScript runner, shared skill configuration and documented
Bazel invocation change. Live calls remain manual.
