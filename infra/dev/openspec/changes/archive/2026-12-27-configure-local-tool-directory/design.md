## Context

The development role installs AL in the account's local binary directory.

## Goals / Non-Goals

Share that directory across worktrees. Leave runner settings and rollout alone.

## Decisions

Use a single absolute `--repo_env` setting in the workstation bazelrc.
The root workspace owns tool names and fallback behavior.

## Risks / Trade-offs

Only trusted programs belong in this directory. Check the packaged file
and exercise the setting with an isolated Bazel invocation.

## Verification

The Ansible syntax test passed. Its runfiles manifest maps both bazelrc
files to their checked-in sources. A Bazel query with the managed dev1 file
selected the existing AL installation. The same query without the setting
selected none. The runner file has no local tool directory. No playbook ran.
