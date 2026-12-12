---
title: Agents
---

## Start with the task

This is the repository-wide default. A nearer `AGENTS.md` takes precedence
within its subtree. Applicable repository policy overrides conflicting skill
steps. Follow the remaining steps within the user's authority.
Read the applicable policy chain and the owning `README.md`. Inspect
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

Establish the requested outcome and authority before acting. Questions and
standalone reviews authorize investigation and a reply to the user only.
A follow-up question preserves prior authority.

| Request                    | Repository edits         | Commit, push and PR      | Live infrastructure                 |
| -------------------------- | ------------------------ | ------------------------ | ----------------------------------- |
| Question or investigation  | Read only                | No                       | Read only                           |
| Standalone review or audit | Report findings only     | No                       | Read only                           |
| Repository change          | In scope                 | Yes, unless withheld     | Read only                           |
| Deployment                 | As separately authorized | As separately authorized | Exact requested operation and scope |

The primary agent owns material trade-offs and consequential verdicts.
Review findings supply evidence without adding acceptance criteria. During
authorized implementation, fix in-scope blockers and tiny related defects
and report other findings.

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
- For authorized publication, validate, commit, push the task-owned feature
  branch and create or update its pull request through `al-delivery`.
  The standing authorization above explicitly includes sending reviewed task-owned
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

This table owns routing. Each skill owns its procedure. Select individual
OpenSpec operations through the table in `al-openspec`.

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
| Authoring or rendering Mermaid diagrams                                           | `mermaid-diagrams`                                                                    |
| Creating or extending a product description from observed behavior                | `product-description`                                                                 |
| Manual ComfyUI work on a supplied endpoint, including when the runner is declined | [Image-generation command-line access](infra/image_gen/README.md#command-line-access) |
| ComfyUI image generation, image-generation rentals, pose guidance or experiments  | `repo-image-gen`                                                                      |
| Authoring, editing, or rendering OpenPose body keypoints                          | `repo-openpose`                                                                       |
| Android app build, packaging, or publication                                      | `android`                                                                             |
| Opening, editing, rendering, or exporting a `.blend` asset                        | `repo-blender`                                                                        |
| Judging a Blender model against supplied visual references                        | `blender-reference-fidelity` alongside `repo-blender`                                 |
| Video creation, editing, conversion, muxing, or media validation                  | `repo-video`                                                                          |
| Creating, editing, previewing or rendering HyperFrames compositions               | `repo-hyperframes`                                                                    |
| Host Codex model, provider, authentication, or shared-config migration            | `codex-migration`                                                                     |
| Every repository change, specifications, or continuation state                    | `al-openspec`                                                                         |
| Adding or updating a repository skill                                             | `bazel-rules-skill`                                                                   |
| Proofreading, polishing or rewriting supplied prose without content review        | `spellcheck`                                                                          |
| Proofreading with a content review or fact-check                                  | `spellcheck-and-review`                                                               |
| Publishing an article to the blog                                                 | `alwaldend-blog`                                                                      |
| Uploading a blog post to X as an Article draft, or a 429 from X                   | `x-article-upload`                                                                    |
| Complete repository build-and-test health check                                   | `al-checks`                                                                           |
| Computing a development, nightly, or weekly version                               | `al-versioning`                                                                       |
| Reviewing a PR, commit range, or other bounded change set                         | `review-agent`                                                                        |
| Preparing authorized repository changes for publication or handoff                | `al-delivery`                                                                         |
| Synchronizing an advancing remote base, or rebasing task-owned commits            | `al-rebase`                                                                           |
| Reviewing a substantial or inefficient session at task close                      | `agent-ergonomics-review`                                                             |

Use [`review-agent`](.agents/skills/review-agent/SKILL.md) for every
requested review of repository changes, including
PRs, commits, staged changes, working-tree changes, and supplied patches.
Select it explicitly; its upstream metadata disables implicit invocation. Apply
the relevant repository standards through the policy and owning language skills.

For committed reviews, the following rule overrides the skill's use of
`HEAD` and its single-argument diff. Resolve the requested candidate and
target to commit IDs. For a pull request or committed branch, compute their
merge base and run `git diff <merge-base-oid> <candidate-oid>`. For a requested
commit range, use its specified endpoints. Inspect callers, tests and other
supporting files at the candidate revision with `git show <candidate-oid>:<path>`
or an equivalent revision-bound read. Include local changes only when the
user requests that scope.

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
If formatting overlaps unrelated edits, reproduce it on a clean task
candidate and include only the independently verified formatter changes.
Exclude disposable build outputs and include required generator-maintained
files updated through their owning workflow. Commit and push legitimate
task-owned source and configuration unless the user says otherwise, with binary
artifacts only through Git LFS. `al-delivery` owns gates, commits, push, and
requests.

## Testing

- Write needed failing behavioral tests before implementing each change.
  When a defect discovered later needs new coverage, reproduce the failure
  on the affected revision before fixing it, then verify the test passes on
  the corrected candidate.
- Highly prefer end-to-end (E2E) tests as the sole testing mechanism. Use them
  to verify that complex features work. At the end of E2E tests, produce a
  verifiable and repeatable artifact.
- Before implementing behavior in isolation, identify its failure modes
  and write the corresponding tests.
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
it, and record revisions and observation times. Preserve failure evidence
and a stable defect name.

## Recover blocked work

Preserve existing work. After interruption, recheck authority, the candidate
and mutable inputs before resuming the recorded action. Repeat checks and
reviews invalidated by changes.

If a required skill is missing, check `.agents/skills/<name>/SKILL.md` and
the source declared in `.agents/BUILD.bazel`. If a tool or validation
service fails, diagnose the failed step and use a supported equivalent
when it satisfies the same requirement. Continue
independent authorized work. Report the exact blocker, unverified outcomes
and next action. Keep dependent actions blocked, including publication while
any required gate is unresolved.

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
