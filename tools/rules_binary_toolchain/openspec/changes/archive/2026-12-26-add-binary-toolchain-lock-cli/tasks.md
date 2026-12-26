## 1. Implement offline lock management

- [x] 1.1 Expose `init`, `inspect`, and `validate` with JSON results. Refuse an existing destination on initialization.
- [x] 1.2 Implement `get`, `put`, and `remove` for a named group, including all historical archive versions. Preserve other groups and ordered archive actions.
- [x] 1.3 Check the optional destination digest and validate the complete result before replacing it. Keep publisher, network, cache, and release-policy dependencies outside the command.

## 2. Verify the public CLI

- [x] 2.1 Transfer a group between locks with `get` and `put`, replace it, then remove it. Verify the resulting locks and the preservation of other groups, historic archives, and runtime-file declarations.
- [x] 2.2 Verify failure cases for an existing initialization path, malformed input, mixed group names, and a stale digest. Compare the destination bytes before and after each failed edit.
- [x] 2.3 Exercise the commands offline and verify a representative edited lock through the Bazel ruleset consumer.

## Archive review

The lock CLI and TestLockLifecycle cover offline initialization, complete
group transfers, stale digest rejection and preserving unrelated entries.
