---
name: al-delivery
description: >-
  Verify, commit, push and publish task-owned changes on the selected forge,
  then inspect and resolve feedback. Excludes standalone read-only reviews.
---

# Deliver repository changes

Apply the root `AGENTS.md` authority and disclosure rules. Use the dedicated
feature worktree and preserve unrelated work. For authorized changes, proceed
through delivery without another permission request solely for publication
to the verified destination. Diagnose automatic approval refusals as such
and never bypass them.

## Choose the repository remote and forge

Use the explicit destination or existing PR repository. Otherwise use the
branch's configured upstream remote, falling back to `origin`. Confirm the
identity through the sanitized provider report. Carry `--remote <name>` through
delivery. Resolve ambiguity, mismatched fetch and push repositories, forks,
unknown actual bases or ownership before mutation. Keep the same repository
and forge even if another mirror has easier tooling. Never rewrite a remote
or duplicate a PR to change adapters.

## Choose the pull-request base

Target the repository trunk (`master` here) by default. Create stacked pull
requests only when the user explicitly asks for them. A request to split a
change into separate PRs, or dependencies between those changes, does not
authorize stacking or an intermediate integration base.

For a split, start each branch from freshly fetched trunk, keep each diff
scoped to its part, and link any merge prerequisites in the PR descriptions.
Publish each PR only after its required validation gates pass. If an
unmerged prerequisite prevents a dependent candidate from passing, publish
the ready prerequisites first and defer the dependent PR. After the
prerequisite merges, synchronize that branch with trunk, validate it, and
then publish. A blocked check grants neither a gate exception nor authority
to merge a prerequisite or create a stack. Inspect an existing PR's actual
base before changing history. Never silently retarget it or rewrite a shared stack.

## Select the entry point once

From the feature worktree root check `command -v al`. Prefer the installed
command. Override any inherited `BUILD_WORKSPACE_DIRECTORY` explicitly.

```sh
al delivery --repository "$PWD" provider --remote origin
```

If absent, use `bazel run //projects/al:al -- delivery provider`. For repeated
calls without a host command, build once with
`bazel run --script_path=out/task/al //projects/al:al` and invoke
`out/task/al delivery ...`. Refresh after tool changes. Diagnose failures
before proceeding. Keep remote URLs and tokens out of diagnostics.

Read only the selected forge's procedure and the sections needed for the
current step. Keep the shared gates below for **both** forges. Reuse an
unchanged provider report for remote selection. Refresh mutable branch and
PR evidence as the procedure requires.

- [Forgejo](references/forgejo.md) uses `inspect-publication` where supported,
  `$al-rebase` and the pinned `fj`. Check the remote branch and PR before
  retrying interrupted work. The GitHub adapter cannot publish here.
- [GitHub](references/github.md) uses guarded AL inspection, preparation,
  publication, review and verification. Use the adapter for supported
  operations. Never substitute manual Git or `gh` mutations.

## Act on ergonomics findings before preparation

For substantial work or recurring friction use `$agent-ergonomics-review`
before preparing the candidate. Correct actionable in-scope findings and
record the outcome in task evidence. For remaining findings, record sanitized
evidence, owner, next action and verification criterion in the owner's
OpenSpec change or as a follow-up here. Report outstanding work at handoff.
Keep raw diagnostics in ignored scratch. No separate artifact is needed
without actionable findings.

## Resolve OpenSpec changes before preparation

Trunk should have no active OpenSpec changes except those intentionally
left open with a documented reason and next action. Examples include work
spanning several PRs, pending post-merge verification and blocked work.
If you encounter an unexplained active change outside the task, flag it for
its owner at handoff. Leave it untouched and continue delivery.

Before preparing a commit on either forge, use `$al-openspec` to check each
task-owned change against its acceptance criteria and implementation evidence.
A fully checked task list alone is insufficient.

- For accepted work, record the evidence, validate and archive the change in
  its owning workspace using `$openspec-archive-change`. Inspect the resulting
  baseline specs and run the owner's `:validate_test`. Include the archive
  move and any spec updates in the candidate for checks and review.
- If acceptance is still pending, keep the change active. Record the missing
  evidence and next action in the change and report both at handoff. Revisit
  it when the evidence becomes available. All publication gates still apply.

## Check the prepared candidate

Inspect ownership, refs, previous PR state and the complete task diff before
preparing a single aggregate commit. Never rewrite shared, stacked,
human-owned, unrelated or ambiguous history. Run configured formatters,
review changes and stage only owned paths or hunks. Follow the selected
forge procedure and [commit conventions](references/commits.md).

Use `$al-bazel` for affected-test selection and execution. For changes to
the build graph, also use `$repo-bazel`.

1. Run `git diff --check` over the prepared range, ordinary affected Bazel
   checks, root `bazel test //:repo_quality_test` and semantic lint with
   `bazel build --config=lint <targets>`. Select affected targets from the
   actual diff, component owners, BUILD/MODULE structure and consumers.
   Root changes alone do not require `//:all`. For ruleset releases also
   verify public archives from a separate consumer workspace. Inspect
   representative output. Exclude unrelated dirt from verification. Keep
   useful diagnostics in ignored scratch, diagnose failures and block
   publication until all required checks pass.
2. Before every PR creation or update explicitly select `$review-agent`.
   Locally review the entire merge-base-to-prepared-candidate diff including
   docs and configuration. Look for counterexamples in supported callers,
   deployed state and persisted data. Perform both checks yourself and
   include them in any independent review brief.

   - **Hardcoding.** Trace values that vary by user, environment or deployment
     from their owner to their consumers. Try a supported nondefault value to
     expose ignored settings or duplicated defaults. Keep protocol constants
     and required invariants fixed.
   - **Complexity.** Check whether existing APIs or a simpler path can replace
     duplicated logic, redundant branches or unnecessary layers. Preserve
     required compatibility and prefer the final contract for new interfaces.

   Record the base, candidate, verdict and finding dispositions in task
   evidence. Briefly state what you checked and found for each check.
   Fix in-scope defects. Neither tests nor remote feedback replaces review.

3. After any candidate edit prepare again and repeat required checks,
   including message-only changes. Let Bazel decide reuse from declared
   inputs. Inspect stamp-sensitive outputs when identity matters. Repeat
   local review if the diff changed. Use the selected forge's publication
   guards. Never treat a receipt or a clean checkout as proof checks passed.

## Complete review and handoff

Do not request Codex reviews or post Codex mentions to initiate them.
Inspect feedback on the selected forge after every PR creation or update.
If an enabled remote review started for the exact final head, wait for an authoritative
terminal result, then reinspect its findings. Poll at modest intervals only
when the selected monitor exposes execution state for that head. Silence or an
unchanged inventory does not prove completion. If no available mechanism can
observe the outcome, make a bounded attempt and report it as unverifiable; do
not wait indefinitely or retrigger the review. Report failed or cancelled runs
explicitly. Publishing a new head invalidates an older review's completion.

Evaluate findings against the request and touched contracts. For valid
in-scope defects, fix, prepare, check, review and publish again before
replying. Explain inapplicable feedback before resolution. Respect provider
limits, receipt guards and human edits. Never post routine progress comments.
Verify final publication through the forge procedure and confirm no requested
change remains uncommitted.

External comments must end exactly with
`LLM-disclaimer: This comment was generated by an LLM.` Issues and other
external artifacts use the corresponding type-specific final disclaimer;
documentation, code, binaries, and conversational responses do not need one.
Report the changed files, verification commands and actual results, and PR or
publication state, including local review and remote feedback outcomes
separately. A linked task report may hold detailed commands. Distinguish
failed checks, unavailable provider capabilities, and unverified review outcomes
from completed work.
