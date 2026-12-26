# Repository Evolution Specification

## Purpose

Define how the alwaldend/src monorepo evolves its shared structure, build
system and development workflows. Component behavior is specified in each
owner's local OpenSpec workspace. The original baseline was inspected at source revision
`550d7e79b1f5fdbc2b6017b75178471d6914082f` on 2026-09-08 and incorporates the
OpenSpec migration delivered with this specification. Changes in `infra/src`
record repository evolution; they do not collect unrelated component work or claim
runtime health or deployed infrastructure.

Sources: [repository map](../../../../../README.md), [agent policy](../../../../../AGENTS.md),
[root build](../../../../../BUILD.bazel), [project boundary](../../../../../projects/README.md),
[infrastructure boundary](../../../../README.md),
[tool boundary](../../../../../tools/README.md), [OpenSpec workflow](../../README.md),
[workspace procedure](../../../../../projects/al/skills/al-workspace/SKILL.md),
and [goal migration record](../../migration.md).

## Requirements

### Requirement: Component ownership and source boundaries

The repository MUST keep component purpose and publication boundaries in the
nearest owner README, executable and dependency structure in BUILD and MODULE
files, and agent policy in the applicable AGENTS.md chain. Specifications SHALL
describe component requirements with links to these owners.

#### Scenario: Select an implementation owner

- **WHEN** a change affects a project, tool or infrastructure component
- **THEN** its owning documents and Bazel workspace determine the affected
  paths and supported consumers
- **AND** a repository-wide catalog or specification does not grant broader
  publication or execution authority

### Requirement: Reproducible Bazel development

Repository agent build and test operations MUST use `al bazel` in the
owning workspace with pinned dependencies and the repository's shared agent
configuration. Generated dependency and catalog files MUST be updated through
their owning generator.

Every nested module that declares `MODULE.bazel` MUST declare only
dependencies its own sources use, with a resolvable version or an override
that applies when that module is the root. Every nested module directory MUST
appear in the root `.bazelignore` so root target expansion does not cross the
workspace boundary. Each nested workspace MUST build and test standalone.

#### Scenario: Change a shared dependency

- **WHEN** an implementation adds an external build input
- **THEN** its owner records an immutable version and integrity information
- **AND** applicable generated locks and package checks validate the declared
  dependency through the pinned build workflow

#### Scenario: Build a nested module standalone

- **WHEN** a nested Bazel workspace is built or tested on its own
- **THEN** its module graph resolves without depending on root-only overrides
- **AND** the workspace builds and tests through its shared configuration

#### Scenario: Expand root targets across a nested boundary

- **WHEN** the root workspace expands targets beneath a nested module directory
- **THEN** the nested workspace is excluded by the root ignore list
- **AND** root expansion neither loads nor silently omits that module

### Requirement: Isolated implementation and evidence

Repository modifications MUST use a dedicated feature branch and linked
worktree. The repository SHALL own that procedure in a `al-workspace` skill
that runs before the first mutation or task-scratch write, so isolation and
scratch placement are established before `al-delivery` is loaded. Task
scratch MUST remain under ignored `out/<task>/` in the applicable workspace,
and configurable temporary and cache locations SHALL point there. Delivery
SHALL exclude disposable build outputs and include required
generator-maintained files updated through their owning workflow. Acceptance
SHALL identify the candidate and relevant checks and representative output
before delivery.

#### Scenario: Finish a repository change

- **WHEN** an authorized implementation is ready for delivery
- **THEN** task-owned changes pass applicable formatting, quality and semantic
  checks and are committed and published through the repository procedure
- **AND** unrelated edits, scratch and protected data are excluded

#### Scenario: Begin a task that writes

- **WHEN** a task will modify repository files or write task-owned scratch
- **THEN** the agent verifies the feature worktree and branch before the first
  write
- **AND** task-owned scratch and configurable temporary locations stay under
  the ignored `out/<task>/` directory

#### Scenario: Prepare the delivery candidate

- **WHEN** the delivery procedure stages the candidate
- **THEN** disposable build outputs are excluded
- **AND** required generator-maintained files are included after their owning
  workflow regenerates them

### Requirement: Declarative infrastructure authority

Persistent infrastructure configuration MUST be defined in checked-in owning
infrastructure code. Infrastructure operations MUST require the user's exact
operation and scope authorization; an implementation validation request SHALL
NOT authorize live deployment.

#### Scenario: Validate an infrastructure specification

- **WHEN** an agent adds or updates an infra component specification
- **THEN** it inspects source and runs applicable offline checks
- **AND** it does not infer deployed state or execute live apply or deployment
  from the existence of the specification

### Requirement: OpenSpec coverage and work state

Each direct project in `projects/` and `infra/` SHALL keep its baseline
specifications and maintained changes in its own `openspec/` workspace.
`infra/src/openspec` SHALL describe evolution of the repository itself,
including shared structure, build system and development workflows. The
repository root SHALL NOT collect component specifications or change records.
Every repository change MUST use an OpenSpec change in its owning workspace,
including trivial edits, documentation, configuration, and dependency changes.
A matching active change SHALL be reused when available, and artifacts SHALL
remain proportional to scope. Read-only questions and reviews do not require
a change record. Maintained work SHALL preserve outcome, decisions, tasks and
requirement deltas. Existing task authority MUST survive workflow transitions.

#### Scenario: Change a component contract

- **WHEN** a change affects a project's supported behavior
- **THEN** its specifications and change artifacts remain in that project's
  `openspec/` directory
- **AND** the pinned CLI and context routing select that owner workspace

#### Scenario: Evolve the repository itself

- **WHEN** a change affects the monorepo's shared structure or development workflow
- **THEN** `infra/src/openspec` records its repository requirements and evolution
- **AND** component contracts remain with their respective owners

#### Scenario: Resume unfinished maintained work

- **WHEN** an agent resumes a named OpenSpec change
- **THEN** it reads that owner's change artifacts, candidate, evidence and next action
- **AND** unfinished or blocked acceptance remains explicit until evidence
  supports completion

#### Scenario: Validate a standalone project

- **WHEN** a project has its own Bazel module
- **THEN** repository OpenSpec validation still checks its declared local workspace
- **AND** a successful repository check does not omit that project's requirements

#### Scenario: Make a trivial change

- **WHEN** an agent makes a one-line repository correction
- **THEN** it selects or creates a matching owner-local OpenSpec change before
  editing, with small artifacts and skip_specs if behavior is unchanged
- **AND** the record adds no approval gate to already authorized work

#### Scenario: Conduct a read-only review

- **WHEN** the task only inspects a bounded change set and reports findings
- **THEN** no new OpenSpec change is required for that review
- **AND** the review itself does not authorize implementation or publication

### Requirement: Removed legacy goal record

The repository MUST NOT carry a goal tool, goal store, or goal skill, and MUST
NOT reintroduce a goal record format as a maintained work channel. Maintained
work SHALL use the owning component's OpenSpec workspace. The change SHALL
identify the removed component.

#### Scenario: An agent selects durable-work tooling

- **WHEN** an agent needs durable intent, tasks, or continuation state
- **THEN** it uses the owning component's `openspec/` workspace through the
  pinned CLI
- **AND** no goal command, skill, or store is available or documented as an
  active channel

#### Scenario: A reader needs the removed implementation

- **WHEN** a reader needs a file from the removed goal component
- **THEN** the change and migration record name the removed tree
- **AND** the reader retrieves the file from git history at the removal
  commit's parent

### Requirement: Rule scripts and generated documentation

Bazel rules MUST NOT embed templated executable content in rule source. A rule
that needs an executable MUST reference an ordinary checked-in script and
supply its inputs as declared arguments or data files. Every public rule set
MUST generate stardoc documentation for its public `.bzl` entry points, and the
repository's main documentation output MUST include that generated
documentation.

#### Scenario: A rule needs to run scripted logic

- **WHEN** an implementation needs a rule to run a script
- **THEN** the script is checked in as a normal file with its own target and receives data through arguments or a declared data file
- **AND** generated shell or program text does not live in the `.bzl` source

#### Scenario: A rule set exposes public rules

- **WHEN** a project publishes a public Bazel rule or macro
- **THEN** it declares stardoc coverage for the declaring file
- **AND** the generated pages appear in the repository documentation build

### Requirement: Bazel rule modules are tool components

First-party standalone Bazel rule modules SHALL live under `tools/<module>/`.
Their relocation MUST preserve module names, supported public rule and macro
interfaces, standalone workspace resolution, generated rule documentation,
and owner-local specifications. Repository consumers and discovery mechanisms
MUST resolve their new source locations through the owning declarations.

#### Scenario: Consume a relocated rule module

- **WHEN** a root or nested workspace loads a relocated rule module through its
  supported module name and public rule interface
- **THEN** the module resolves from its new tool-owned location
- **AND** its supported build behavior remains available without changing the
  public module identity

#### Scenario: Discover a relocated owner's specifications and rules

- **WHEN** repository documentation, skill discovery, or OpenSpec validation
  traverses the relocated modules
- **THEN** it selects the modules' new owner paths
- **AND** generated rule documentation and existing component specifications
  remain included in their declared outputs and checks

### Requirement: Rule tools do not publish dedicated project landings

The relocated rule modules SHALL have no dedicated project landing-site
configuration. After authorized retirement, their selected landing repository
and DNS declarations MUST be absent from the owning infrastructure, and
shared-catalog consumers MUST exclude those retired repositories. Retirement
MUST preserve unrelated repositories, sites, access grants, and authentication
resources.

#### Scenario: Build or import the remaining repository catalog

- **WHEN** the catalog is projected for GitHub or GitLab after rule-landing
  retirement
- **THEN** the retired landing repositories are absent
- **AND** remaining repositories retain their catalog identities, names, and
  configured access behavior

#### Scenario: Retire a selected landing site

- **WHEN** the owning declarative workflows execute the user's explicitly
  authorized retirement scope
- **THEN** the selected Pages repository and matching DNS record are removed
- **AND** the reviewed plans and postconditions show no unrelated deletion or
  replacement

### Requirement: Thin CI workflow wrappers

Repository CI workflows MUST be maximally thin wrappers. Executable logic SHALL
be implemented in `bazel run` targets or committed scripts; workflow YAML SHALL
contain only declarative orchestration and short command invocations. The
discoverable `repo-ci` skill SHALL document this rule and link owning sources.

#### Scenario: A workflow needs executable job logic

- **WHEN** a workflow requires resource checks, authentication, parsing, loops,
  or other executable behavior
- **THEN** that behavior resides in a committed implementation invoked by the
  workflow, preferably through `bazel run`
- **AND** inline programs, heredocs, and composite-action YAML do not substitute
  for the implementation

#### Scenario: An agent changes repository CI

- **WHEN** an agent discovers the repository skills for CI work
- **THEN** `repo-ci` explains the workflow and command boundaries, authentication
  constraints, and applicable offline and live validation entry points

### Requirement: Shared repository CI entry point

Every repository CI workflow SHALL use the local `tools/ci/action` action
after checkout. The action SHALL build a launcher with
`bazel run --config=ci --script_path=… //tools/ci`, execute it without a shell,
and propagate failure. The entry point SHALL run the build, test and semantic
lint phases from the root Bazel workspace against normal `//...` targets.
Runner infrastructure acceptance probes SHALL run separately.

#### Scenario: Run normal CI

- **WHEN** the action runs repository CI
- **THEN** the shared command builds, tests and lints the root with the CI profile
- **AND** Bazel applies its normal exclusions for manual and incompatible targets
- **AND** ignored directories are never launched as independent workspaces

#### Scenario: One build fails

- **WHEN** the build phase fails
- **THEN** the command still attempts the test and lint phases and reports failure
- **AND** Forgejo receives all phase results and the command attempts Bazel
  server shutdown

### Requirement: Compose repository policy with skill routing

The root `AGENTS.md` SHALL keep repository-wide constraints visible: fact
ownership, infrastructure and approval authority, mandatory delivery,
worktree isolation, protection of unrelated work, confidentiality, and naming
and communication standards. Execution detail SHALL live with the skill that
owns it, and the root document SHALL route to that skill through one compact
"When to load a skill" table ordered by task phase. Each routing entry SHALL
name the trigger and the skill without restating the skill's procedure.

Initial reads SHALL depend on the task: applicable policy and the owning
README first, and BUILD or MODULE declarations only when implementation or
validation depends on them.

#### Scenario: An agent starts an unfamiliar task

- **WHEN** an agent begins work in a subtree
- **THEN** it reads the applicable `AGENTS.md` chain and the owning `README.md`
- **AND** it inspects BUILD or MODULE declarations only when the task depends
  on them
- **AND** it loads the skill whose routing trigger matches the current phase

#### Scenario: A procedure needs to change

- **WHEN** a repository-wide procedure changes
- **THEN** the change belongs with the skill that owns it, not in the root
  policy
- **AND** the root document retains only the routing entry and any
  repository-wide constraint

### Requirement: One authoritative source per fact

Each fact SHALL have one authoritative source. Independently maintained
duplicates SHALL be treated as defects even when the original is hard to
reach; the owner SHALL be extended or parameterized instead of copied.
Generated projections, fixtures, and concise summaries that identify their
source are projections rather than duplicates.

#### Scenario: A generated file restates an owned fact

- **WHEN** a checked-in generated file, fixture, or summary restates a fact
  owned elsewhere
- **THEN** it identifies its source and regeneration workflow
- **AND** it is not treated as an independently maintained duplicate

### Requirement: Trunk-only CI scheduling

The repository CI workflow SHALL trigger automatically only on pushes to
`master`. It SHALL also support explicit calls from trusted workflows and
check out the event revision before loading the local CI action.

#### Scenario: Push to trunk

- **WHEN** a commit is pushed to master
- **THEN** the workflow checks out that exact revision and invokes tools/ci/action

#### Scenario: Other events

- **WHEN** a feature branch, tag or pull request changes
- **THEN** this workflow does not schedule a CI job

### Requirement: Bound Bazel server lifetime in Forgejo CI

On Forgejo, the shared CI command SHALL attempt to shut down the root
Bazel server after all build, test and lint phases have run.

#### Scenario: A phase fails on Forgejo

- **WHEN** any CI phase fails
- **THEN** the command attempts the remaining phases and then tries to shut
  down the root Bazel server
- **AND** it reports any phase or shutdown failure

#### Scenario: Run shared CI locally

- **WHEN** the CI command runs outside Forgejo
- **THEN** it leaves Bazel server lifecycle to the local user

### Requirement: Develop the ISO ruleset in the root Bazel workspace

The repository SHALL build and test the ISO ruleset in the root Bazel workspace.

#### Scenario: CI selects the ISO ruleset

- **WHEN** repository CI builds and tests the root `//...` targets
- **THEN** it includes the ISO ruleset in the root phases
- **AND** it runs no separate workspace phases for the ISO ruleset

### Requirement: Scan the repository checkout and Git history

Repository CI SHALL run credential detection over the current tracked checkout
and over the Git history reachable from the event revision.

#### Scenario: A tracked file contains a credential

- **WHEN** CI scans the checked-out event revision
- **THEN** the checkout scanner inspects the tracked files
- **AND** the Git scan independently inspects the reachable Git history

### Requirement: Forgejo repository CI reporting

Repository CI running on Forgejo SHALL provide a collapsible log group for each
Bazel phase and a job summary with the result and elapsed duration of each phase
in each workspace.

#### Scenario: One phase fails

- **WHEN** a Bazel phase fails in Forgejo
- **THEN** its diagnostics remain available in the workspace and phase group
- **AND** the summary marks the phase as failed and lists the results of the
  remaining phases
- **AND** the action reports failure

#### Scenario: Bazel prints failed-test output

- **WHEN** Bazel includes a failed test's output in the Forgejo test log
- **THEN** the test's output is available in its own collapsible section
- **AND** the test phase shows the test result directly when expanded

#### Scenario: Bazel prints routine diagnostics

- **WHEN** Bazel prints setup or progress messages and warnings in Forgejo
- **THEN** the messages and their continuation lines are available in a
  collapsible diagnostics group within the phase
- **AND** errors and their continuation lines are visible when the phase is
  expanded

#### Scenario: The action builds and then runs the CI command

- **WHEN** the Forgejo action builds the CI command
- **THEN** the launcher diagnostics have a collapsible section within the
  launcher build group
- **AND** any launcher build failure is visible when the build group is expanded
- **AND** the group closes before execution of the compiled command

#### Scenario: Run the command locally

- **WHEN** the command runs outside Forgejo
- **THEN** it streams the phase logs as plain text

### Requirement: WASI SDK sysroot directory input

The LLVM toolchain SHALL consume the pinned WASI SDK sysroot for
`wasm32-wasip1` as a single directory artifact.

#### Scenario: LLVM generates the WASI system module map

- **WHEN** Bazel analyzes a WASI compilation that uses LLVM's system module map
- **THEN** the WASI sysroot label resolves to one directory input

### Requirement: Root-owned ruleset development

The repository SHALL build and test its first-party rulesets from the root
Bazel workspace and provide standalone archives with their public rule labels.

#### Scenario: A consumer loads a published archive

- **WHEN** a standalone workspace resolves one of the archives through a registry
- **THEN** it can load the module's existing public rules

#### Scenario: CI runs the repository checks

- **WHEN** repository CI builds and tests the source checkout
- **THEN** the root wildcard selects every migrated ruleset under its
  repository-relative package path

### Requirement: Repository CI generation and lint checks

Repository CI SHALL check Gazelle-generated BUILD files in the root workspace for drift and run
the semantic lint profile. The Forgejo summary SHALL show the lint result.

#### Scenario: A generation or lint check fails

- **WHEN** Gazelle finds BUILD file drift or the semantic lint profile fails
- **THEN** repository CI reports failure and preserves the diagnostics
- **AND** CI attempts its other phases

### Requirement: Apply task authority across procedures

The applicable [agent policy](../../../../../AGENTS.md) SHALL govern
conflicting skill steps. Agents MUST retain the user's scope across reviews,
interruptions and recovery.

#### Scenario: Review a candidate different from the checkout

- **WHEN** a skill would include local edits in a committed review
- **THEN** the reviewer uses the requested commit endpoints and inspects
  callers and tests at the candidate revision
- **AND** a standalone review only reports findings

#### Scenario: Find a coverage gap during implementation

- **WHEN** a newly discovered defect needs test coverage
- **THEN** reproduce it before correcting it and verify the corrected behavior

#### Scenario: Resume after a blocked step

- **WHEN** prerequisites fail or the candidate changes
- **THEN** preserve work, recheck affected evidence and continue independent
  authorized steps
- **AND** report outstanding verification and withhold publication while a
  required gate is blocked

### Requirement: Workspace cleanup on shutdown

The project SHALL configure Bazel to remove the workspace output base on
shutdown and stop the server after four hours of inactivity.

#### Scenario: Idle workspace

- **WHEN** a project server has been idle for four hours
- **THEN** the server shuts down and removes its output base

#### Scenario: Explicit shutdown

- **WHEN** a developer runs `bazel shutdown` in the project
- **THEN** the output base disappears and the workspace sources remain
