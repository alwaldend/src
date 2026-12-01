## Context

The module extension calls `binary_toolchain_lock_parse` and selects archives
by toolchain name and locked version. Registration may expose a toolchain
under a different Bazel name. The checked-in examples include several
toolchains in one lock, commands that act on extracted files, and binaries
that need adjacent runtime files.

## Goals / Non-Goals

Provide a repository-local executable at the proposed Bazel label
`//tools/rules_binary_toolchain/cmd/binary_toolchain_lock`. Ship the first
working release mapping for shfmt. Adding the executable to standalone ruleset
releases is a separate packaging decision.

## Decisions

Expose these operations to maintainers and to the repository updater:

| Operation                                                                           | Input                                                                         | Result                                                                                                        |
| ----------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `inspect --lock FILE --json`                                                        | One lock                                                                      | Its digest, toolchain IDs, versions, archives, and supported operations. Read-only and offline.               |
| `report --lock FILE [--toolchain ID] --published-before UTC --cache-dir DIR --json` | One lock and cutoff                                                           | Current and eligible target versions per toolchain, with publication evidence or a reason an entry is manual. |
| `update --lock FILE --requests FILE --published-before UTC --cache-dir DIR --json`  | Expected digest and a list of toolchain ID, current version, and exact target | One validated lock replacement and a structured summary of applied entries.                                   |

The coordinator repeats `--toolchain ID` for exactly the selected registrations.
An unselected toolchain triggers no release lookup. Direct callers may omit
the selector to report on all toolchains in the file.

For a repository update, the coordinator passes the effective cutoff and the
staged lock path. For direct use, derive the default cutoff from the same
repository policy; an explicit cutoff may tighten it. Use a single shared
policy reader when implementing both entry points. Treat the caller's cache
directory as optional with the same worktree-local default. Diagnostics go to
stderr. A malformed request, stale lock, or failed verification exits nonzero
and preserves the original lock.

Inspect JSON without executing lock actions. Use the existing Starlark parser
and archive selection as the conformance authority. Exercise the real Bazel
consumer on staged output. Keep update-specific validation close to the CLI:
reject ambiguous identities, partial archive coverage and unsupported action
shapes. Keep publisher mappings here. For shfmt use the upstream release's
publication time and each selected asset's upload time, enforcing the cutoff
on the later time. Reuse trusted release metadata and recheck asset bytes
against the publisher checksum, including on cache hits.

Compute all replacements in memory before writing. Change the selected
toolchain version, matching archive version, download URL and SRI together.
Preserve unrelated entries, order of actions, downloader options, platform
constraints, output paths and runtime files. Validate and atomically replace
the lock only when its input digest still matches. Leave the existing lock
schema intact. The coordinator performs cross-workspace verification and
publication of the combined diff.

## Risks / Trade-offs

The lock describes how Bazel obtains a pinned artifact. A URL alone does not
identify a reliable release feed, checksum scheme or publication date. Allow
inspection of valid locks with unsupported update mappings and report the
reason. Filename matches alone do not establish active registration.
