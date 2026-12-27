---
name: al-checks
description: >-
  Run every normal Bazel build and test in this repository, including its
  root-owned rulesets, preserve restricted command logs, diagnose every failure,
  and report the issues and fixes as a Markdown table. Use for a complete
  repository health check or release-readiness audit across all workspaces.
  Use al-bazel for package checks and affected-test selection.
---

# Check the full repository

## Run the complete check

1. Read the root `AGENTS.md` and follow `$al-bazel` for invocation.
2. From the repository root, run:

   ```sh
   mkdir -p out/al-checks
   bazel run \
     --script_path=out/al-checks/run_full_repo_check \
     //projects/al/skills/al-checks:run_full_repo_check
   out/al-checks/run_full_repo_check
   ```

   `--script_path` writes a launcher without running it. The first command can
   therefore exit and release its Bazel output-base lock before the launcher
   starts the checker and its child Bazel processes. Do not replace these two
   commands with a direct `bazel run` of the target: the checker would
   then wait on the lock held by its own enclosing Bazel invocation.

   The checker builds and tests `//...` from the root, including the
   first-party rulesets. It checks any additional `MODULE.bazel` workspace
   declared in `.bazelignore` from its own directory. It uses the same
   workspace discovery as CI.
   It continues after failures so one run covers the whole repository. Child
   commands use the normal machine output-user-root; Bazel assigns each
   workspace its own output base below it.

3. Note the printed run directory. Read its `report.md` for the command matrix.
   Raw stdout and stderr are combined in its `logs/` directory with mode 0600.
   The run directory and its `logs/` directory have mode 0700. Each workspace
   reuses its normal hashed output base across build and test phases and later
   audit runs.
4. Inspect each failed command's log with targeted searches and the narrowest
   useful context. Do not paste a raw log wholesale. In particular, redact
   credentials, secret-scanner candidates, private infrastructure values, and
   other sensitive data.

### Resume after interruption

The launcher prints the private checkpoint path before starting the first build.
After a process interruption, resume from that file:

```sh
out/al-checks/run_full_repo_check --resume out/full-repo-check/run.RUN_ID/checkpoint.json
```

Use the printed path for the interrupted run. The new run writes its own
checkpoint and retains completed phases and their original logs. An in-progress
phase executes again. The checkpoint must identify the same clean Git commit,
workspace plan and target counts. If counts grow on that candidate,
`--allow-universe-growth` rechecks each workspace whose count increased.
Use ordinary full checks for dirty worktrees or older reports without a source
identity. Use `--json-report PATH` to export the final JSON report to a
task-owned file. The checker protects Git-tracked destinations. The rolling
checkpoint stays at the printed run-directory path.

Do not add Build Event Protocol output, invocation environment dumps, or
machine-local settings. The Bazel logs are sufficient for diagnostics, and raw
BEP can contain the client environment.

## Diagnose every result

- Identify every failed build or test label printed by Bazel. If one root cause
  appears in multiple commands, group it into one row and enumerate all
  affected labels.
- Trace failures to repository code or configuration when possible. Use
  targeted Bazel queries and focused log excerpts; do not settle for the final
  `Build did NOT complete` line.
- Distinguish repository defects from missing local tools, unavailable external
  services, flaky tests, and other environment limitations.
- Give a concrete fix for each root cause. Name the file, dependency,
  toolchain, configuration, or test behavior that should change.
- Treat skipped or incompatible targets as coverage gaps, not passing results.
  List them after the issue table when Bazel reports them.
- Do not implement fixes unless the user also asks for them.

## Report the outcome

Return a Markdown table with these columns:

| Workspace | Phase | Affected target(s) | Root cause | How to fix | Evidence |
| --------- | ----- | ------------------ | ---------- | ---------- | -------- |

Use one row per distinct root cause. If every command passes, include one row
whose affected target and root cause are `None`. After the issue table, include
the complete command matrix from `report.md`, with exact commands, exit
statuses, durations, and the run-directory path.

This check covers Bazel's normal wildcard expansion for the listed repositories.
Bazel excludes targets tagged `manual`, skips incompatible targets, and does
not expand optional configuration matrices such as `--config=harbor`;
disclose those limits in the report rather than describing them as checked.
