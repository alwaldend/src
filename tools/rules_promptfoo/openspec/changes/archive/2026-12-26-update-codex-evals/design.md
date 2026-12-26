## Context

Configuration validation loads the test files without starting the SDK.
The CLI checks package compatibility only on the first request.

## Goals / Non-Goals

Exercise that boundary without network access or credentials in CI.
Keep the existing skill cases and their grading criteria.

## Decisions

Choose the newest stable SDK in Promptfoo's supported range and match its
bundled CLI. Exercise the real provider against a local CLI fixture. Retain
the isolated subject and judge workspaces and the serialized local login.

## Risks / Trade-offs

The fixture can detect startup failures but cannot establish login validity
or model quality. Verify those separately with the manual suites.

## Verification

At `0b88ade1c`, all 44 skill configurations validated offline. Every live
case then hit the SDK version check. The new provider test reproduced that
failure without a login and passed after the upgrade.

- **SDK compatibility.** Promptfoo 0.128.0 accepts Codex SDK versions from
  0.156.1 up to but excluding 0.173.0. Use 0.172.0 with its matching packaged
  CLI. The Node 24 engine floor is 24.15.0, above the old 24.13.0 pin.
- **CLI launch.** The exact-version probe started Bazel's Node wrapper with
  an empty environment. The wrapper requires `JS_BINARY__NODE_BINARY`.
  Use the provider's opt-out for that probe with the explicit host CLI.
  The live run used Codex 0.177.3. The managed profile name is required
  even for a read-only invocation. Define it locally with read-only access.
- **Isolation.** All six manual targets rejected a default scratch directory
  below the execution root's `.agents` link. The shared run command puts
  scratch under the Bazel output base. It preserves the isolation check.
- **Judging.** Both product-description prompts returned answers but the
  implicit grader failed to load the required permission profile. Select
  the same explicit Codex judge as the other rubric suites.
- **Account tools.** The first full run recorded ten connected app reads
  and eight web searches in the subject traces. Empty homes alone did not
  isolate these self-contained cases. Disable apps, plugins and web search
  for subjects and judges and check the new run's event types.
