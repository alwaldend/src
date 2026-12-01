## Context

The ruleset registers archives whose name and version match the selected
toolchain. A lock may retain older archives for that name. Archive records
carry ordered actions, platform constraints, binary paths, and runtime globs.

## Goals / Non-Goals

Provide a repository-local offline editor for any lock in the ruleset format.
Release discovery, release-age policy, downloads, artifact verification, and
caching belong to callers such as the planned repository updater.

## Decisions

Use `init` to create a new empty lock without overwriting an existing file.
Use `inspect` for the inventory and lock digest and `validate` for structural
validation. All operations use `--lock` and return JSON by default. Accept
`--json` for explicit format selection. When invoked from the workspace root
with Bazel, relative `--lock` and `--input` paths refer to that root.

A group consists of the toolchain record and all archives whose
`toolchain_name` matches it, including archives for historical versions.
`get --toolchain NAME` exports the complete group. `put --toolchain NAME
--input BUNDLE` consumes that representation, validates its identities and
replaces or inserts the entire group. `remove --toolchain NAME` removes the
same group. Operations identify toolchains by their lock names.

Decode the config directly into Go structs with `encoding/json` and encode
those same structs after editing. Only Bazel's keyword arguments take
arbitrary JSON values. Keep their numbers as `json.Number` and their arrays
in order. A no-op keeps the original file bytes. A changed config may be
reformatted, including object member order.

Build and validate the resulting document before replacing the destination.
Preserve unrelated groups, archive options and action order. With
`--expect-sha256`, compare the exact input lock bytes against the caller's
digest before applying `put` or `remove`. Preserve the original file when
validation or the digest check fails.

## Risks / Trade-offs

A caller editing the result of `get` must retain the historical archives it
wants to keep when calling `put`. A successful structural check establishes
that the document can describe a toolchain. Checking releases, asset contents,
or executable behavior requires a separate publisher or consumer workflow.
