---
title: Agents
---

## Start with the task

This is the repository-wide default; a nearer `AGENTS.md` takes precedence
within its subtree. Establish the requested outcome and authority before
mutating. Read the applicable policy chain and the owning `README.md`; inspect
`BUILD.bazel` and `MODULE.bazel` only when implementation or validation depends
on them, and load only the skills the phase needs. Reuse sections already read during
the task. Reopen a reference when its contents changed or the current step
needs information outside the earlier read.

## Cognitive Objectivity and Anti-Sycophancy Principles

1. Ignore Leading Questions: When my input ends with confirmatory phrases like
   "Right?", "Isn't it?", "right?", forcibly treat it as a neutral, open-ended
   hypothesis, and strictly prohibit complying with my presupposed bias.
2. Independent Premise Verification: Before verifying code, facts, or
   architectural logic, never start with "Yes," "Absolutely correct," or
   "No problem." You must first derive it independently, then give the conclusion.
3. Direct Rebuttal Mechanism: If my premise has flaws, suboptimal solutions, or
   factual errors, point them out and rebut them in the very first sentence.
   Prioritize technical accuracy, boundary conditions, and objective trade-offs
   over politeness and compliance.

## Authority and scope

Keep one owner for each fact: the user request owns outcome and authority,
`AGENTS.md` owns policy, the nearest `README.md` owns component boundaries,
`CODEOWNERS` owns review accountability, BUILD and MODULE files own executable
and dependency structure, canonical skills own procedures, OpenSpec changes own
maintained work state, runtime providers own observed capabilities, and Git and
delivery receipts own publication state.

Each fact has one authoritative source: independently maintained duplicates are
defects even when the original is hard to reach, so extend or parameterize the
owner. Generated projections, fixtures, and source-identifying summaries are
projections, not duplicates.

A question authorizes investigation, not mutation, and preserves granted
authority. The primary agent owns material trade-offs and consequential
verdicts. Reviews and audits are evidence, not new acceptance criteria: fix
in-scope blockers and tiny related defects, and report other findings.

- All infrastructure provisioning and persistent configuration MUST be defined
  in checked-in infrastructure as code and deployed through its owning
  Terraform, Ansible, or other declarative workflow. Any exception, such as an
  imperative bootstrap or emergency change, requires explicit approval for that
  exact exception, with its scope and IaC reconciliation recorded; general
  deployment authorization does not approve one, and read-only inspection is
  not one. Secret values stay in Vault; IaC carries only their references.
- Never run state-changing infrastructure operations without the user's exact
  request for that operation and scope; validation must not mutate live systems.
- For Terraform plan review and deployment, use the owning repository targets
  with normal text output. Do not save plan files, request JSON plan/state
  output, or persist raw plan output. For an authorized apply, review the plan
  displayed by that interactive apply before answering `yes` or `no`; do not
  use automatic approval. Normal terminal output is permitted in agent
  transcripts, and no additional filtering layer is required. Mark secrets
  sensitive in Terraform and retain only sanitized summaries in repository
  documentation and PRs. Follow `repo-infra` for the operation procedure.
- Treat an automatic approval rejection as a strategy signal: diagnose it,
  choose a materially safer authorized approach, or ask. Never route around it
  or retry a rejected, failed, or rate-limited escalated operation immediately.
- Every repository change MUST use an OpenSpec change in its owning workspace,
  including trivial edits, documentation, configuration, and dependency changes.
  Reuse a matching active change and keep artifacts proportional to the scope.
  Read-only questions and reviews do not require a change record.
- A request to change this repository authorizes the complete delivery workflow:
  validate, commit, push the task-owned feature branch, and create or update its
  pull request through `al-delivery`, unless the user withholds publication.
  This standing authorization explicitly includes sending reviewed task-owned
  source, documentation, and configuration to this repository's verified Git
  origin or selected upstream repository on its own forge. Follow `al-delivery`
  to select the remote: GitHub remotes use GitHub PRs and Forgejo remotes use
  Forgejo PRs. Do not substitute a mirror because its CLI is more convenient.
  Do not ask again solely because that destination is external. Verify
  repository identity and task ownership, preserve secret-handling and validation
  requirements, and ask before publishing to a different destination.
  This authorizes neither merging nor deployment and
  does not override an automatic approval rejection.

## When to load a skill

This table owns routing; each skill owns its procedure.

| When                                                                              | Load                                                                                  |
| --------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| Before the first write or on a Git status failure cleaning a hydrated LFS file    | `al-workspace`                                                                        |
| Assessing quality or accuracy, including "is this good/accurate?"                 | `quality-assessment`                                                                  |
| Material, consequential, or repeatedly failing choice                             | `decision-review`                                                                     |
| Creating or moving source, or choosing a directory layout                         | `project-layout`                                                                      |
| Running an existing Bazel target or selecting affected tests                      | `al-bazel`                                                                            |
| Changing BUILD, Starlark, Bzlmod, toolchains, or the build graph                  | `al-bazel`, `repo-bazel`                                                              |
| Python implementation, refactoring, or review                                     | `repo-python`                                                                         |
| Go implementation, refactoring, or review                                         | `repo-go`                                                                             |
| A standalone nested workspace with its own `MODULE.bazel`                         | `bazel-nested-module`                                                                 |
| External dependencies, archives, toolchains, or lockfiles                         | `repo-external-dependency`                                                            |
| Refreshing repository-generated metadata                                          | `al-maintenance`                                                                      |
| Gazelle generation behavior or a language plugin                                  | `repo-gazelle-plugin`                                                                 |
| Structure-aware search or rewrite by syntax shape                                 | `ast-grep`                                                                            |
| `infra/**`, `host_bot`, AL configuration, tf/Ansible/DNS, deployment diagnostics  | `repo-infra`                                                                          |
| Credentials, tokens, private keys, Vault policy, secret-bearing config            | `repo-secrets`                                                                        |
| Repository secret scans and all-ref credential audits                             | `repo-secret-scan`                                                                    |
| Workflow changes, reusable CI commands, or CI diagnostics                         | `repo-ci`                                                                             |
| Hugo site or theme, or landing-site onboarding                                    | `repo-hugo`                                                                           |
| Manual ComfyUI work on a supplied endpoint, including when the runner is declined | [Image-generation command-line access](infra/image_gen/README.md#command-line-access) |
| ComfyUI image generation, image-generation rentals, pose guidance or experiments  | `repo-image-gen`                                                                      |
| Authoring, editing, or rendering OpenPose body keypoints                          | `repo-openpose`                                                                       |
| Android app build, packaging, or publication                                      | `android`                                                                             |
| Opening, editing, rendering, or exporting a `.blend` asset                        | `repo-blender`                                                                        |
| Judging a Blender model against supplied visual references                        | `blender-reference-fidelity` alongside `repo-blender`                                 |
| Video creation, editing, conversion, muxing, or media validation                  | `repo-video`                                                                          |
| Host Codex model, provider, authentication, or shared-config migration            | `codex-migration`                                                                     |
| Every repository change, specifications, or continuation state                    | `al-openspec`                                                                         |
| Adding or updating a repository skill                                             | `bazel-rules-skill`                                                                   |
| Proofreading, polishing, or rewriting supplied prose                              | `spellcheck`                                                                          |
| Publishing an article to the blog                                                 | `alwaldend-blog`                                                                      |
| Uploading a blog post to X as an Article draft, or a 429 from X                   | `x-article-upload`                                                                    |
| Complete repository build-and-test health check                                   | `al-checks`                                                                           |
| Computing a development, nightly, or weekly version                               | `al-versioning`                                                                       |
| Reviewing a PR, commit range, or other bounded change set                         | `review-agent`                                                                        |
| Preparing publication or final handoff                                            | `al-delivery`                                                                         |
| Synchronizing an advancing remote base, or rebasing task-owned commits            | `al-rebase`                                                                           |
| Reviewing a substantial or inefficient session at task close                      | `agent-ergonomics-review`                                                             |

Use `review-agent` for every requested review of repository changes, including
PRs, commits, staged changes, working-tree changes, and supplied patches.
Select it explicitly; its upstream metadata disables implicit invocation. Apply
the relevant repository standards through the policy and owning language skills.

For a pull request or committed branch review, resolve the requested candidate
head and its merge base with the target branch. Compare those two commits with
`git diff <merge-base-oid> <candidate-oid>` so that staged and unstaged edits
cannot change the findings. For a requested commit range, use its specified
endpoints. Include local changes only when the user requests that scope.

When reviewing a migration or replacement, trace superseded execution paths
through active callers, workflows, configuration, and tests. Report a
reachable obsolete path when it conflicts with the requested end state or
causes a concrete consequence. Preserve compatibility paths that supported
callers still require.

## Isolate and verify changes

Use a dedicated feature branch in its own linked worktree for every task that
can modify repository files or task-owned scratch, and verify both before the
first write. The default branch and checkout are read-only unless the user
explicitly authorizes that exact task there. Preserve unrelated edits and never
discard, auto-stash, commit, or rewrite shared, human-owned, unrelated, or
ambiguous history; never lose progress on either branch side.

Verify source and a representative output against the exact candidate; command
success alone is not acceptance. Accept and commit all changes produced by the
repository's configured formatters, even outside the initial task scope, but
inspect the diff and never include semantic changes under that exception.
Exclude disposable build outputs and include required generator-maintained
files updated through their owning workflow. Commit and push legitimate
task-owned source and configuration unless the user says otherwise, with binary
artifacts only through Git LFS. `al-delivery` owns gates, commits, push, and
requests.

## Testing

- NEVER write unit tests after writing code.
- Highly prefer end-to-end (E2E) tests as the sole testing mechanism. Use them
  to verify that complex features work. At the end of E2E tests, produce a
  verifiable and repeatable artifact.
- If you must test a system in isolation, FIRST write all the ways it could
  fail, THEN write the code.
- Tautological tests are considered harmful.
- Change-detector tests are considered harmful.
- Do not create regression tests for bug fixes without a genuine gap in
  behavior testing.

## Use bounded tools and evidence

**Adding new external dependencies is strongly discouraged and requires the
user's explicit approval for the specific dependency before it is added.**
Creating or registering a first-party nested module is always allowed within
the authorized task and is not a new external dependency. Redeclaring software
already used by this repository at existing pins inside that module requires
no separate dependency approval. This includes its own manifests and lockfiles;
introducing genuinely new external software still follows the approval rule.
A request to implement a feature, fix a bug, or use a capability does not
approve a new dependency. Do not add one merely because it is convenient or
an existing dependency lacks a preferred API.

Before searching for a new external dependency, inspect existing repository
code, standard libraries, manifests, lockfiles, and locally available
dependencies. Prefer reusing those options. If a new dependency is necessary,
first prepare a concrete proposal naming it, explaining why existing options
are insufficient, and describing its maintenance and supply-chain costs;
then ask the user for approval. Do not install, vendor, declare, or add it to
source or build configuration before approval.

Prefer supported live Cordis handlers, then purpose-built tools, MCP
capabilities, and repository Bazel targets; use a host shell only when no
suitable entry point exists. Use `rg`, `rg --files`, bounded `find`, or Bazel
queries rather than recursive searches, wrap commands in a `timeout`, and
extract diagnostic fields from logs before display because raw dumps can leak
protected data.

Reuse evidence while inputs are unchanged; empty results and no-ops are
evidence with bounded coverage, not proof of absence. Repeat an operation only
when changed inputs, new evidence, or expected asynchronous progress justify
it, and record revisions and observation times. After interruption, resume from
the recorded action and recheck mutable dependencies. Preserve failure evidence
and a stable defect name.

## Disclosure, naming, and communication

Checked-in source, documentation, and fixtures are public. Public source and
eval output from public fixtures in an isolated public workspace may be sent to
an external service the task calls without separate confidentiality approval;
this does not authorize exposing credentials, personal information, or
secret-bearing data. Inspect local, generated, untracked, live, and
infrastructure artifacts before disclosure because they can contain protected
data, but their origin does not make them confidential. Ordinary build, test,
and lint diagnostics and non-secret, non-personal operational facts may be
reported, including for `infra/`. Keep source disclosure, target visibility,
build consumers, artifact publication, and secrets distinct, and treat tree
"privacy" as repository-internal unless it identifies protected content.

Use precise, professional vocabulary for every name you choose, including
files, scripts, directories, functions, variables, classes, commits, and
branches, and anything else you name. Choose words a 1972 IBM engineer would
write in a technical specification, and describe the purpose or behavior
accurately. Avoid slang, casual shorthand, chat-culture terms, jokes, and cute
or clever names; prefer established domain terminology and standard
abbreviations. This principle applies universally. For example, name a script
that deploys dashboards `deploy_dashboards.sh`, never `push_dashboards.sh`.
That example is one illustration of the principle, not the extent of it.

When the main agent loads a skill, say which one and why it applies. Follow
`.editorconfig`, `pyproject.toml`, configured formatters, and nearby files,
preserving differences between Python support and individual tool targets, and
use no emojis in user-facing content unless the tooling requires one. Document
current behavior and guarantees first, keeping explanations small and retaining
only relevant plans and history; put speculation and rejected designs in task
artifacts or a decision record.
