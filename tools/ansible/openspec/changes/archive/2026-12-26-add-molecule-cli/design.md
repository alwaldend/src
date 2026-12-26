## Context

Molecule invokes Ansible subprocesses by their standard command names. The
Bazel Ansible targets provide those executables as runfiles with underscore
names.

## Goals / Non-Goals

**Goal:** Run the CLI with the same Ansible dependencies and executables as
the other `tools/ansible` targets.

**Non-goal:** Provision disposable guests or add role scenarios.

## Decisions

- Resolve Molecule through the native Ansible `uv.lock` and existing pip hub.
- Expose the required runfiles through temporary links named for the Ansible
  commands. Prepend their directory to `PATH` for Molecule and its subprocesses.
- Use the invocation directory under `bazel run` so Molecule discovers the
  caller's scenarios. Direct execution uses the current directory.

## Risks / Trade-offs

Upstream Molecule or Ansible changes can affect subprocess or plugin discovery.
Validate `--version` and a localhost scenario after dependency updates.
