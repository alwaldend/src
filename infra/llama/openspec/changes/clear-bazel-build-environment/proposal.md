## Why

The `run-codex` launcher reaches the Codex profile through `bazel run
//infra/llama:codex`, and Bazel exports its `BUILD_*` variables to the launched
binary. The variables survive the launch script's `exec` into the Codex
session and its shells. An inherited `BUILD_WORKSPACE_DIRECTORY` pointing at a
build workspace with a detached HEAD selects that worktree for tools that
resolve the repository from the environment instead of the working directory.

## What Changes

- Clear `BUILD_WORKSPACE_DIRECTORY`, `BUILD_EXECROOT`, `BUILD_WORKING_DIRECTORY`,
  and `BUILD_ID` in the Codex launch script before the final `exec`, so the
  session and its shells inherit a clean environment.
