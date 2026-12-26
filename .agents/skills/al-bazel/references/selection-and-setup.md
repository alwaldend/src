# Affected tests and setup

## Select tests affected by Git changes

Use `al bazel test` when the task calls for selecting tests affected by a Git
change range. Keep ordinary `bazel build`, `bazel test`, and semantic lint for
explicit target requests and other required checks. This command selects tests;
it is not a generic Bazel wrapper or a delivery step.

With an installed or task-local AL executable:

```sh
al bazel test --base origin/master --dry-run //projects/widget/...
al bazel test --base origin/master //projects/widget/...
```

Choose the base Git ref explicitly. Target patterns bound the requested test
scope and default to `//...`. Use `--workspace PATH` to select another Bazel
workspace, including a nested module. Selection uses Git changed paths and
Bazel dependency queries in that workspace; it does not implicitly cover every
workspace in the monorepo. `--dry-run` queries and reports the selection without
running the tests. Inspect the report's selected targets and any fallback
reason before describing its coverage.

Missing or deleted paths and build configuration changes can require selecting
the full requested test scope. That conservative fallback is not proof that
all repository checks ran. A failed Git or Bazel query is a failure, never an
empty successful selection. Preserve its diagnostics and diagnose it before
claiming that no tests were affected.

The command invokes Bazel for graph queries and test execution. No AL profile
or generic flag passthrough is involved; Bazel retains its normal configuration
and cache.

## Account defaults

Agent output defaults belong in the account's `~/.bazelrc`, as described in
the repository setup guide at `projects/alwaldend.com/content/docs/misc/repo.md`.
The bot account's configuration is managed by
host Ansible at `infra/dev/ansible/files/bazelrc`.
Normal builds do not require AL or a named agent profile. Change persistent
host configuration through its owning declarative workflow; a source task
does not authorize deploying it. Command-line options can override user
defaults when a task requires different output or test behavior.

## Install or update AL

For frequent use, build the local source and explicitly install the standalone
command only with host installation authority.

```sh
bazel run //tools/al:install
al delivery provider
```

The installer atomically updates `~/.local/bin/al`. Check that directory
is on PATH. Rerun the target for updates. AL has no executable cache or
`al tool` command. See `projects/al/docs/delivery/README.md`.

For task-only execution, pass `-- --directory "$PWD/out/task/bin"` to the
same target and invoke `out/task/bin/al` directly. This keeps the executable
inside ignored task scratch and does not change the shared host installation.
