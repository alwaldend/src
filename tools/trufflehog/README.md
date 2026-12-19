---
title: Trufflehog
description: Trufflehog
languages:
  - bzl
tags:
  - bzl_rules
---

The normal `//tools/trufflehog:repo_test` scans the history reachable from the
checked-out `HEAD` and skips unrelated local refs. Run the manual
`//tools/trufflehog:repo_all_refs_test` target explicitly when an audit must
include every local Git ref, such as T3 checkpoint refs from other worktrees.
The normal `//tools/trufflehog:repo_checkout_test` scans the tracked checkout
with TruffleHog's filesystem source. Bucket downloads are outside the checkout.
It requires tracked files to match `HEAD`. Git metadata and untracked files
stay outside the scan. Historical LFS payloads are outside checkout coverage.

The tests use the `external` tag so Bazel reruns them when undeclared Git
history or refs change instead of reusing a previous test result.

The [rules project](../../projects/rules_trufflehog/README.md) supplies the
scan-only wrapper. The tests disable credential verification and update checks.
They use the rules module's default scanner without specifying a binary label.
`allowlist.json` records exact approvals with a reason. Historical approvals
use a full commit ID. A checkout approval for a file without comment syntax can
use the complete file's SHA-256 digest. See the [policy contract](../../projects/rules_trufflehog/README.md#exact-finding-policy).

For a reviewed synthetic credential in current source, prefer a
`trufflehog:ignore` comment on the same physical line, followed by a short reason.
The pinned scanner honors these comments before emitting results. They do not
affect earlier Git revisions: retain exact commit-and-line entries for historical
findings whose source lacks the comment. Do not add a current-commit entry for a
fixture already covered by its inline comment.

Inline-ignored results are absent from the wrapper's events and counts. To inspect
them explicitly, run the pinned CLI with `--no-ignore-tag`, `--no-verification`,
and `--no-update`, selecting the required source scope and retaining output locally.

Output preserves original findings as JSON events with a `suppressed` flag and
ends with total, suppressed, and unmatched counts. A successful repository test
means zero unmatched findings; approved findings are still counted and retained.
Policy errors, incomplete results, and scanner errors fail the test even when
every decoded finding is approved. Add entries only after reviewing the exact
source location and recording the reason.

Use the [repository secret-scan skill](../agents/skills/repo-secret-scan/SKILL.md)
for scan execution, original local finding retention, and triage.

## Links

- Repo: https://github.com/trufflesecurity/trufflehog

The pinned upstream binary and toolchain are owned by
[`rules_trufflehog`](../../projects/rules_trufflehog/README.md). This package's CLI
label forwards to that same binary; the former root third-party package has been removed.
