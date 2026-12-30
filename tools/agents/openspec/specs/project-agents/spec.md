# Agents Specification

## Purpose

Describe the reusable repository skills and their packaging and discovery
contract as owned by `tools/agents`. Component behavior, repository policy,
and requested authority remain at their own owners.

Sources: [project README](../../../README.md),
[project packaging](../../../BUILD.bazel), and
[discovery declaration](../../../../../.agents/BUILD.bazel).
Original baseline source revision: `550d7e79b1f5fdbc2b6017b75178471d6914082f`,
observed 2026-09-08; durable-work routing includes this OpenSpec migration.

## Requirements

### Requirement: Preserve natural fact ownership

This project SHALL keep component behavior at its owning README and
implementation, repository policy at applicable `AGENTS.md` files, and
requested outcome and action authority in the user interaction. Project
documentation SHALL NOT independently authorize actions.

#### Scenario: A document describes an unimplemented interface

- **WHEN** a document describes an interface without an implemented provider
  and supporting evidence
- **THEN** it states that status explicitly rather than implying a supported
  runtime capability

### Requirement: Package canonical skills separately from discovery

Enabled repository skills SHALL have canonical project-owned directories and
`skill_library` targets. Each skill SHALL grant `//.agents:skill_discovery`
read access. `.agents/BUILD.bazel` SHALL declare the complete discovery set
through `skills_write`, and `.agents/skills/` SHALL expose relative symlinks to
the canonical directories while archive-backed skills are materialized as
regular files beside them. The discovery directory SHALL contain only those
managed entries. The removed goal skill SHALL NOT be reintroduced.

#### Scenario: An agent discovers a reusable procedure

- **WHEN** an enabled skill is selected through `.agents/skills/`
- **THEN** its content comes from its canonical owning project without creating
  a second Bazel package for the discovery link

#### Scenario: Add or rename a skill

- **WHEN** a contributor adds a canonical skill
- **THEN** they add its `:skill` label to the `.agents/BUILD.bazel` declaration
  and grant `//.agents:skill_discovery` visibility
- **AND** `//.agents:write_skills` regenerates the links and
  `//.agents:write_skills_test` verifies the exact state

### Requirement: Use OpenSpec for maintained work

Maintained agent-system work SHALL use this project's OpenSpec changes for its
proposal, acceptance requirements, tasks, and continuation evidence. Migrated
goal history SHALL remain available as historical evidence with its original
acceptance and observation limits.

#### Scenario: Work resumes after migration

- **WHEN** an agent continues maintained repository-agent work
- **THEN** it follows the corresponding OpenSpec change and retained migration
  history instead of creating a new legacy goal record.

### Requirement: Bound claims made from evaluations and catalogs

Documentation SHALL distinguish offline eval-configuration validation from
behavioral correctness, configured capability declarations from runtime
availability, and stored observations from current provider health.

#### Scenario: An offline skill evaluation configuration passes

- **WHEN** the configured Promptfoo validation target succeeds
- **THEN** the result establishes validity of the evaluation harness without
  claiming successful skill routing or real task completion.

### Requirement: Typed Python development guidance

The discoverable repo-python skill SHALL require type hints throughout Python
code and identify the owning dependency manifest, shared tool configuration,
generated files, and pinned validation workflows.

#### Scenario: Add Python implementation

- **WHEN** an agent selects repo-python for a Python change
- **THEN** it is instructed to annotate parameters, return types, and variables,
  preserve component support constraints, and use owning Bazel workflows
- **AND** project support metadata and shared tool settings are distinguished

### Requirement: Evidence-based change review

The repository SHALL require the pinned upstream review-agent skill for bounded
change reviews, including bugs and applicable repository standards. Its upstream
instructions and invocation metadata SHALL remain unchanged. The source archive
SHALL have an immutable commit and integrity pin, with license and provenance
retained. Discovery SHALL be generated from the archive-backed skill target. It SHALL identify the
candidate and comparison baseline, evaluate affected behavior and consumers,
and report actionable findings with evidence and consequence. It SHALL
preserve the distinction between reviewing and authorizing modifications or
external review messages. Each finding SHALL be discrete, actionable,
introduced by the change, demonstrable from code or an applicable contract,
and meaningful to correctness, security, performance, or maintainability.
The reviewer SHALL inspect the complete diff, exclude speculation and harmless
style preferences, and confirm findings through relevant tests or call sites.

#### Scenario: Review a pull request

- **WHEN** the requested change set is a pull request
- **THEN** the review identifies its exact head and base, inspects the applicable
  policy and affected owners, and reports evidenced findings with file locations
- **AND** it does not post comments, fix source, or merge without authorization

#### Scenario: Review working-tree changes

- **WHEN** the requested change set is staged or uncommitted source
- **THEN** the review identifies the baseline and the included index, worktree,
  and untracked content, and bounds claims to that observed candidate
- **AND** it investigates relevant consumers beyond changed lines as needed

#### Scenario: Insufficient evidence or no actionable finding

- **WHEN** inspection cannot prove a suspected defect or finds no actionable issue
- **THEN** the response distinguishes uncertainty and validation limits from
  confirmed bugs without inventing findings or treating passing checks as proof

#### Scenario: Review against a base branch with an ahead upstream

- **WHEN** the requested comparison branch has a configured upstream ahead of
  its local ref
- **THEN** the reviewer selects that upstream and computes the candidate's
  merge base before inspecting the actual changes
- **AND** unrelated base-branch changes are not treated as candidate defects

#### Scenario: Report a qualifying regression

- **WHEN** a concrete introduced defect passes the finding eligibility gate
- **THEN** the result provides a severity-prefixed imperative title, a minimal
  changed file location, and a short explanation of the trigger and consequence
- **AND** it continues reviewing the remaining diff and reports every qualifying
  finding before the overall assessment and validation limits

### Requirement: Select maintained work before implementation

The al-workspace and al-openspec procedures SHALL apply the repository's
AGENTS.md requirement to select or create an owner-local OpenSpec change for
all repository modifications, including trivial changes. They SHALL preserve
existing authority and keep artifacts proportional to the requested work.

#### Scenario: Correct a single documentation typo

- **WHEN** an agent begins a one-line documentation correction
- **THEN** it verifies isolation and selects a matching owner-local OpenSpec change
  before editing, reusing an active matching record where possible
- **AND** it uses skip_specs for work without a behavioral delta rather than
  inventing requirements or requesting redundant approval

### Requirement: Repository OpenSpec integration

The al-openspec skill SHALL define owner selection, pinned
CLI invocation, and maintained-work conventions, and SHALL route operation
procedures to the discoverable upstream OpenSpec skills. It SHALL NOT independently
maintain generic create, apply, specification-writing, or archive procedures.
Repository policy SHALL remain owned by AGENTS.md.

#### Scenario: Apply work in a component workspace

- **WHEN** an agent implements a maintained component change
- **THEN** the integration skill selects the owning OpenSpec workspace and pinned
  Bazel invocation, and routes implementation procedure to openspec-apply-change
- **AND** the upstream operation skill owns artifact instructions and task steps

#### Scenario: Validate before archiving

- **WHEN** an implementation is ready for acceptance and archive
- **THEN** the integration skill routes to openspec-verify-change and
  openspec-archive-change while preserving repository validation and authority

### Requirement: Scope this project to reusable skills

`tools/agents` SHALL own reusable cross-repository skills and their
packaging contract. It SHALL NOT maintain a system architecture, roadmap, or
catalog program for agent tooling. Component behavior SHALL stay at its owning
README and implementation, repository policy at the applicable `AGENTS.md`
chain, and requested authority in the user interaction. Build files and
documentation SHALL NOT reference the removed `tools/agents` catalogs, context
capsule, or admission libraries as available interfaces.

#### Scenario: A fresh agent orients in an unfamiliar subtree

- **WHEN** an agent needs applicable policy, owner, and build context
- **THEN** it reads the `AGENTS.md` chain, the nearest owner README, and the
  relevant BUILD and MODULE files
- **AND** it loads the specific skill that matches its task
- **AND** it does not rely on a catalog or capsule that this repository no
  longer provides

#### Scenario: A contributor considers documenting an agent-system design

- **WHEN** a contributor wants to describe agent-system composition in this
  project
- **THEN** the description belongs with the component that owns the behavior,
  or in an OpenSpec change while the work is active
- **AND** this project does not accumulate a maintained architecture or roadmap
  for tooling it does not implement

### Requirement: Evaluate skills without a coverage catalog

Skill evaluation SHALL remain with each canonical skill and SHALL be validated
offline by its `eval_config_test` target. Repository documentation SHALL
distinguish this configuration validation from successful routing or task
completion and SHALL NOT claim behavioral results it did not measure.

#### Scenario: An offline skill evaluation configuration passes

- **WHEN** the configured Promptfoo validation target succeeds
- **THEN** the result establishes validity of the evaluation harness without
  claiming successful skill routing or real task completion

### Requirement: Reusable quality assessment

The repository SHALL provide a discoverable `quality-assessment` skill for
assessing claims, answers, artifacts, and work against their intended purpose.
It SHALL test accuracy and reasoning with relevant evidence, seek strong
counterevidence, reduce agreement and confirmation bias, and distinguish
defects, uncertainty, and preferences. Research effort SHALL be proportional
to stakes and uncertainty. Assessment alone SHALL NOT authorize mutation.

#### Scenario: Ask whether a claim is accurate

- **WHEN** the user asks "is this accurate?" about an identifiable claim
- **THEN** the assessment checks the claim against available evidence, verifies
  material gaps where possible, and gives a calibrated answer with its limits
- **AND** it does not endorse the claim because the user or agent proposed it

#### Scenario: Ask whether an artifact is good

- **WHEN** the user asks "is this good?" about an artifact with a stated purpose
- **THEN** the assessment uses criteria relevant to that purpose, identifies
  strengths and material weaknesses, and suggests useful improvements
- **AND** it does not invent objections, impose tastes as facts, or require a
  decision verdict for a standalone assessment

### Requirement: Decision review composes quality assessment

`decision-review` SHALL use `quality-assessment` as the owner of general
assessment procedure. It SHALL retain decision-specific goal and method
separation, comparison of credible alternatives, material trade-offs, explicit
proceed/revise/ask/refuse verdicts, and reconsideration when evidence changes.
Repository change reviews SHALL retain their existing `review-agent` routing.

#### Scenario: Assess a consequential proposal

- **WHEN** a material proposal needs review before commitment
- **THEN** decision review applies quality assessment and compares credible
  alternatives before issuing its decision verdict
- **AND** the primary agent retains ownership of that verdict and existing
  user authority is preserved

#### Scenario: Review a bounded repository change

- **WHEN** the request is to review a pull request or other bounded change set
- **THEN** the repository's required change-review procedure still applies
- **AND** general quality assessment does not replace that procedure

### Requirement: Remove the standalone question-answering skill

The repository SHALL remove `answer-question` from canonical skill packages,
discovery, and routing. Maintained examples and assessment fixtures SHALL
reference an available skill. Repository policy SHALL continue to preserve the
distinction between a question and authority to mutate state.

#### Scenario: Discover skills after removal

- **WHEN** repository skill discovery is regenerated
- **THEN** it contains quality-assessment and decision-review without
  answer-question or a stale link to its former package
- **AND** the quality-assessment routing no longer overlaps a separate
  generic question-answering skill

### Requirement: First-party nested modules are not new external dependencies

Repository policy and dependency skills SHALL permit creating and registering
first-party nested modules within the authorized task without separate dependency
approval. Redeclaring software already used at existing repository pins in the
module's manifests and generated locks SHALL NOT count as new external software.
Genuinely new external software SHALL retain the existing approval requirement.

#### Scenario: Create a nested rules project

- **WHEN** an authorized project needs its own module using existing pinned tools
- **THEN** the agent creates the module and its manifests and locks without
  requesting redundant dependency approval
- **AND** an explicitly selected project path takes precedence over placement defaults

### Requirement: Repository secret-scan procedure

The repository SHALL provide a discoverable `repo-secret-scan` skill for running
the pinned scanner with an explicit scope, interpreting findings separately
from scan failures, and retaining original local evidence for user inspection.
It SHALL distinguish public source metadata and demonstrated synthetic fixtures
from usable credentials. Redacting a report SHALL NOT be described as remediation
of a credential already committed to public Git history.
The procedure SHALL use scan-only execution without credential verification and
describe exact detector/path/commit/line matching and suppressed/unmatched counts.

#### Scenario: Scan repository history

- **WHEN** the user requests a normal repository secret scan
- **THEN** the procedure selects history reachable from `HEAD`, identifies
  exclusions and working-tree coverage limits, and reports the revision and
  total, suppressed and unmatched finding counts with credential verification disabled
- **AND** an all-ref audit is selected explicitly rather than implied

#### Scenario: Inspect a finding in public Git history

- **WHEN** the operator needs to distinguish a real credential from a false positive
- **THEN** the procedure retains the original values in a restricted local report
  and provides its location together with detector, source path, commit, and line
- **AND** credentials are not copied into a pull request or shared report
- **AND** a public test fixture is not declared harmless solely from its file name

#### Scenario: Scanner terminates with errors

- **WHEN** a scan fails or has not demonstrably completed
- **THEN** the procedure reports that limitation rather than claiming the repository
  has no secrets

### Requirement: Guide Terraform review without plan artifacts

The repo-infra skill SHALL apply the root AGENTS.md Terraform review policy
through the owning repository targets. It SHALL distinguish inspection from
deployment authority and SHALL report incompatible saved-plan-only targets
without bypassing their contract.

#### Scenario: Inspect proposed changes

- **WHEN** an agent is authorized to review a live Terraform plan
- **THEN** it uses normal text output without saving a plan or requesting JSON
- **AND** it retains only sanitized summaries as durable evidence

#### Scenario: Apply an authorized change

- **WHEN** an agent is authorized to apply changes in an owning Terraform root
- **THEN** it reviews the plan displayed by the interactive apply and answers
  yes only when that plan matches the authorized scope
- **AND** an earlier standalone plan does not substitute for that review

#### Scenario: A target accepts only a saved plan

- **WHEN** the owning apply target requires a saved plan file
- **THEN** the agent reports the incompatibility without consuming a saved
  plan, bypassing the guard, or switching to a different target or raw Terraform

#### Scenario: Evaluate agent guidance offline

- **WHEN** the skill's offline evaluation configuration is validated
- **THEN** its cases cover inspection, interactive approval, output retention,
  incompatible targets, and recovery after partial failure
- **AND** the result does not claim live infrastructure behavior was tested

### Requirement: Review migrations for obsolete paths

Repository review policy SHALL require review-agent to trace superseded
execution paths through callers, configuration, and tests. A finding SHALL
identify a reachable path and its consequence for the requested change.

#### Scenario: A migration leaves a superseded path reachable

- **WHEN** a migration establishes one entry point for a workflow
- **AND** that workflow still invokes the superseded entry point
- **THEN** the reviewer reports the active caller and the resulting mismatch
- **AND** the reviewer preserves compatibility paths required by supported callers

### Requirement: Check routing against managed discovery

Repository quality checks SHALL compare skill routes with the discovery
declaration, including operations delegated to the OpenSpec integration.

#### Scenario: Change a skill name

- **WHEN** a discovered skill is renamed without updating its route
- **THEN** validation identifies both the missing and obsolete names

#### Scenario: Select a delegated operation

- **WHEN** an OpenSpec operation is available through the integration skill
- **THEN** validation checks its route there without requiring a second entry
  in the root table

### Requirement: Check shared task routes

Repository checks SHALL detect exchanged trigger assignments for infrastructure, credential handling, source placement and ordinary Bazel execution even if all skill names remain present.

#### Scenario: Exchange two installed routes

- **WHEN** the infrastructure and credential routes select each other's skills
- **THEN** validation identifies the incorrect selections

### Requirement: Keep component credential input private

The Vault credential example SHALL preserve literal input, reject empty or failed reads, and pass the credential only through standard input to the selected command.

#### Scenario: An existing environment variable has the same name

- **WHEN** the operator enters a credential with surrounding whitespace and the input variable was already exported
- **THEN** the command receives the complete input without an extra newline or a copy in its environment

### Requirement: Blender skill discovery

Repository discovery SHALL omit `blender-reference-fidelity` and retain
`repo-blender`.

#### Scenario: Supplied visual references

- **WHEN** an agent opens a Blender file to match supplied photographs
- **THEN** repository guidance selects `repo-blender` without requiring a
  separate reference fidelity skill

### Requirement: Document cognitive objectivity principles

The root `AGENTS.md` SHALL require independent assessment of leading questions
and direct correction of flawed premises. That guide SHALL remain canonical;
the supporting research link SHALL be retained in agent-system documentation
outside `AGENTS.md`.

#### Scenario: Read the repository operating policy

- **WHEN** an agent reads the root guide
- **THEN** it finds guidance on leading questions,
  independent premise verification, and direct rebuttals

#### Scenario: Locate supporting research

- **WHEN** a reader opens `tools/agents/README.md`
- **THEN** the supplied Anthropic research link is available as an external
  reference without embedding it in `AGENTS.md`

### Requirement: Review visual iterations against the intended result

Visual guidance SHALL distinguish intent, integration and execution, preserve approved constraints and challenge the assumption shared by repeatedly rejected alternatives.

#### Scenario: An insert looks detached

- **WHEN** four studies retain the same rejected opening
- **THEN** decision review calls for a comparison that changes the construction and holds settled features fixed
- **AND** quality assessment considers whether removing a distracting detail improves the result even if the geometry is correct

#### Scenario: A saved scene opens with an obstruction

- **WHEN** the render succeeds but a transparent layer hides the subject in the saved editing view
- **THEN** Blender guidance requires checking the reopened view and final render separately

#### Scenario: An animated contact fails between poses

- **WHEN** a character passes a pose check but a gesture looks wrong in motion
- **THEN** Blender guidance calls for checking the approach, contact and release in the shot and from a revealing angle
- **AND** the artist compares playback with the supplied reference, including audible cues when relevant

#### Scenario: An export changes the look

- **WHEN** preview settings change the material response or visible geometry of a shot
- **THEN** Blender guidance distinguishes the preview from the requested deliverable and checks representative frames and the export against the intended look

### Requirement: Render Blender scenes on Vast.ai

The Blender skill SHALL route rental operations to the Blender runbook
and explain how to verify and recover a remote Cycles render.

#### Scenario: An SSH connection drops during a render

- **WHEN** a render loses its SSH connection
- **THEN** the guidance checks the existing rental, job and verified frames before retrying work

#### Scenario: The editor changes a caption after rendering

- **WHEN** the clean sequence is available locally and only an overlay changes
- **THEN** the guidance reuses the frames locally and keeps rental release subject to authorization

### Requirement: Guide new Kubernetes deployments with vendored manifests

Repository routing SHALL direct new Kubernetes deployments to `repo-kustomize` and remote Flux registration to `repo-infra`. The Helm skill SHALL identify Helm as deprecated and retain maintenance guidance for existing deployments.

#### Scenario: Deploy an upstream project through central Flux

- **WHEN** a project needs a new application on a remote cluster
- **THEN** the guidance uses a project overlay over pinned manifests available in Git
- **AND** the platform owns the remote Flux Kustomization and target connection
- **AND** the guidance checks the hub and application outputs separately

#### Scenario: Maintain an existing Helm deployment

- **WHEN** a maintainer requests a fix to a chart already in use
- **THEN** the guidance keeps the existing owner and release identity unless migration is requested
