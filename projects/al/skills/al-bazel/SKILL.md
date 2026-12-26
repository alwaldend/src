---
name: al-bazel
description: >-
  Run repository Bazel commands, group compatible targets, select affected
  tests and diagnose setup or execution failures. Use repo-bazel as well for
  build graph changes.
---

# Run Bazel

Use the Bazelisk-managed `bazel` on PATH with the workspace pin and account
configuration. Use root source labels for first-party packages and rulesets.
Run released rulesets from the consumer workspace with published repository
names. No AL command or named profile is needed for ordinary Bazel work.

```sh
bazel build //path/to:first //path/to:second
bazel test //path/to:first_test //path/to:second_test
bazel run //projects/al:al -- delivery provider
```

Put startup options before the command, command options after it and tool
arguments after `--`. Launched tools may start in runfiles. Pass absolute
paths for caller-owned files unless the tool specifies otherwise. Keep task
outputs in the workspace's ignored `out/<task>/`.

## Limit repeated work

- Batch compatible targets with matching options in one build or test.
  Separate different commands or options, real dependencies, diagnostic
  isolation and unsafe resource contention. Bazel handles parallelism.
  `run` takes one target. For repeated calls use the owning tool's supported
  task-local launcher where available.
- Finish ready CLI work before starting a long build on the same server.
  Budget a bounded deadline for cold analysis and execution using observed
  duration. Wait on the existing process or tool session at useful intervals.
  Quiet output provides no verdict. Check its exit status. Never launch another
  build to poll, infer permission from a previous approval or blindly retry
  after rejection.
- Return the exit status, failing targets and actionable diagnostics. Keep
  large logs local and expand the relevant section on failure. Preserve
  required output such as the complete interactive Terraform plan.
  Invoke required checks on the actual candidate and let Bazel decide reuse.

## Choose a specific procedure

For Git-aware selection using `al bazel test`, portable output defaults or
AL installation, read the matching section of
[affected tests and setup](references/selection-and-setup.md).
Keep explicit target checks and semantic lint in scope.

If Bazel is missing, check Bazelisk provisioning and PATH. For cache or
output-base write failures compare the active sandbox's writable roots with
the managed configuration. A client-selected profile can differ from host
defaults. Use the authorized approval path for the affected command. Correct
persistent settings through the owning IaC workflow only when authorized.
Do not create a duplicate cache in `/tmp`. Distinguish network, credentials
and remote-cache failures from build or test failures caused by the patch.
