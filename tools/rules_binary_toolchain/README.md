---
title: Rules binary toolchain
description: Bazel toolchains for packaged executable binaries
statuses:
  - active
languages:
  - bzl
  - go
tags:
  - bzl_rules
---

`rules_binary_toolchain` creates Bazel toolchains and runnable targets for
packaged executable binaries. Archive entries can include runtime files,
which the generated binary targets expose through Bazel runfiles.

Lock structures reject unknown fields. Archive execution constraints belong under
`toolchain.exec_compatible_with`; the obsolete `rules` field is rejected. Update
producers and locks together when the schema changes. Downloader and execution
keyword dictionaries retain the corresponding Bazel repository API contract.

## Binary toolchain CLI

Use `binary_toolchain` to create, read, validate, and edit local lockfiles
offline. All commands print JSON on success. The optional `--json` flag
selects the same format. Running `binary_toolchain` without a subcommand
displays help.

| Command                                           | Operation                                                                              |
| ------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `init --lock FILE`                                | Create an empty lock. An existing destination is an error.                             |
| `inspect --lock FILE`                             | Show the lock digest, each toolchain's active version, and its selected archive names. |
| `validate --lock FILE`                            | Check that the lock conforms to the ruleset format.                                    |
| `get --lock FILE --toolchain NAME`                | Export a toolchain and every archive for that name, including historical versions.     |
| `put --lock FILE --toolchain NAME --input BUNDLE` | Insert or replace the named group with a bundle in the format emitted by `get`.        |
| `remove --lock FILE --toolchain NAME`             | Remove the named group, including all its archive versions.                            |

Choose the name stored in the lock, including when a Bazel registration gives
it an alias. For `put` and `remove`, pass `--expect-sha256 HEX` with the
digest of the destination lock to reject an intervening change. Validation
checks the lock structure offline. Download URLs, integrity values, and
archive actions remain data throughout these operations.

The input file and its compact JSON encoding must each fit in 32 MiB for
`validate` to succeed. JSON string escaping can increase the encoded size.

Run this example from the workspace root. It copies a group from an existing
lock into a new local lock. Relative `--lock` and `--input` paths under
`bazel run` are resolved against the workspace root.

```sh
tool=//tools/rules_binary_toolchain/cmd/binary_toolchain
source_lock=third_party/com_github_jedisct1_minisign/binary_toolchain.json
mkdir -p out/toolchain-lock-example
destination=out/toolchain-lock-example/binary_toolchain.json
bundle=out/toolchain-lock-example/toolchain.json

bazel run "$tool" -- init --lock "$destination"
bazel run "$tool" -- get --lock "$source_lock" --toolchain minisign >"$bundle"
bazel run "$tool" -- put --lock "$destination" --toolchain minisign --input "$bundle"
bazel run "$tool" -- validate --lock "$destination"
```
