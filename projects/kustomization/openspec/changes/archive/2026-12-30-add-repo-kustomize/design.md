## Decisions

Keep the skill beside the first-party bases and overlays. Bazel verifies upstream pins and updates tracked snapshots for consumers without Bazel. Use the existing platform sync root for Flux registration. Choose the Secret owner according to what can reconcile when the consumer first needs it.

## Risks

A local base can still fetch remote resources through a nested component. Trace all references and vendor every upstream dependency, including pinned inputs, before rendering.

A filtered Git artifact can omit vendored bases even when local builds pass. Check the source paths. Confirm that Vault access and External Secrets Operator are available before assigning a Secret to them.
