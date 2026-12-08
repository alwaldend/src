## Why

The delivery skill presents the root Bazel target as the baseline entry point
and the installed host command as an alternative, so a delivery session can
build and launch a redundant task-local copy even when the host command is
already installed. The host command is installed by the owning
`bazel run //tools/al:install` workflow.

## What Changes

- Prefer the installed host AL command for delivery operations when
  `command -v al` resolves it.
- Document explicit `--repository` selection for direct shell
  invocations, because the command resolves `BUILD_WORKSPACE_DIRECTORY`
  before the current directory.
- Keep the root package target as the fallback and the task-local launcher as
  the repeated-operation form when no host command is installed.
- Add an offline evaluation case for the installed-command preference; the
  existing not-installed case remains valid.

## Capabilities

No software requirement changes; this is a skill-instruction and
skill-evaluation update with `skip_specs: true`.

## Impact

The AL delivery skill's entry-point guidance, its evaluation cases, and the
generated `.agents` discovery projection. The aggregate delivery commit for
this task also carries the Minisign 2.0.0 toolchain update and its own
change record.
