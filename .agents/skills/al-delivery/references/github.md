# GitHub delivery

Use the selected AL invocation and remote from the [shared workflow](../SKILL.md).
Read only the section for the current phase. The adapter assumes a confirmed
same-repository pull request and known base.

## Select transport

GitHub requires both `adapter_available` and `delivery_transport_available` to be
true. SSH is the default Git transport. When SSH is unavailable, or the captured
GitHub remote uses HTTPS, select `--git-transport gh` explicitly on `provider`,
`inspect`, `prepare`, `publish`, `verify`, and other commands in that workflow.
This mode uses HTTPS with the selected `--forge-cli` executable (default `gh`)
as the only host-scoped credential helper. For authentication failures, use
[authentication recovery](authentication.md) before asking for a new
login or changing transport. Do not print tokens or run `gh auth setup-git`. AL does not import
global Git configuration, change remotes, or automatically fall back from SSH.
Receipts bind transport selection: use the same mode when resuming publication
or verification; legacy receipts imply SSH. For example:

```sh
al delivery provider --git-transport gh
al delivery inspect --git-transport gh --base master
al delivery prepare --git-transport gh --base master \
  --path path/to/owned/source --message-file out/task/commit.md \
  --receipt-file out/task/prepare.json
# Run the required checks against the prepared candidate.
al delivery publish --git-transport gh --base master \
  --receipt-file out/task/prepare.json
al delivery verify --git-transport gh --base master \
  --receipt-file out/task/prepare.json
```

## Inspect and prepare

1. Run `inspect`, supplying the intended base when no pull request exists.
   Review the exact refs, OIDs, authorship, status, pull request, refusals, and
   task diff. Decide ownership; never infer it from an author name alone.
   Before consolidation, base synchronization, remote replacement, conflict
   resolution, or recovery, read
   [rewrites and recovery](rewrites.md). Never rewrite shared,
   stacked, human-owned, unrelated, or ambiguous history.
2. Resolve applicable ergonomics findings and
   [OpenSpec changes](../SKILL.md#resolve-openspec-changes-before-preparation). Run the configured
   formatters and inspect their changes before preparing
   the candidate. Put the aggregate commit message and receipt under ignored
   `out/<task>/`. Stage fully task-owned paths with repeated `prepare --path`,
   or stage only owned hunks and use `--use-index`; never blanket-stage. The
   scope must include the entire existing feature diff. For one owned feature
   commit, pass `--rewrite <literal-inspect.local_head_oid>`; omit it for a
   new range. Read [commit conventions](commits.md) before
   writing the aggregate message; the tool adds its disclaimer.
3. Run `prepare --message-file <path> --receipt-file <path>` with that scope.
   Inspect the resulting base-to-head diff, immutable path scope, receipt, and
   returned `head_oid`. Keep the receipt local, trusted, and unedited; it
   binds candidate, repository, endpoints, refs, remote lease, and expected
   pull-request identity. Preparation neither runs checks nor publishes, and
   its receipt does not prove passing checks or grant authority.

## Publish and recover

For a message-only amendment use `prepare --message-only --rewrite <exact-oid>`
and repeat required checks. Keep version-sensitive inputs and ordinary Bazel
cache behavior. A new commit ID alone does not require disabling cache reuse.

Complete the [candidate checks and local review](../SKILL.md#check-the-prepared-candidate)
first. Run `publish --receipt-file <path>` only once those gates pass.
The tool compares current HEAD and tree with the prepared candidate,
rechecks clean source and remote expectations, then owns the exact-lease
push, commit-to-PR projection, and verification. `--no-pull-request` is
available only when no PR already exists. The caller owns the decision
that checks passed; AL does not store or enforce a separate test-results
ledger. A failed required check stops this workflow even when Git state
is clean.

If publication returns `checks_required`, it rebased into a new candidate and
updated the preparation receipt without pushing. Run the required ordinary
Bazel checks on that candidate, and repeat local review if the reviewed diff
changed, then call `publish` with the updated receipt.
Prepare again only if content or message must change. A changed candidate,
receipt, dirty worktree, remote lease, or PR state still requires diagnosis;
never force past a refusal.

After an interrupted or failed publication, use `verify --receipt-file <path>`
and read-only inspection to establish the actual remote state before recovery.
Never blindly repeat the push. When a report contains
`publication_verification_pending`, retain and link its known PR URL and
candidate; `verified: false` means final gates remain incomplete. Use `verify`
for a read-only attempt when the original candidate is still checked out.

A completed push can leave GitHub's PR object at the receipt's exact prior head.
If Git and the branch API identify the already-pushed candidate, diagnose the
original receipt and unchanged PR identity/projection rather than assuming human
edits or waiting indefinitely. Use the PR-only recovery described in
[rewrites and recovery](rewrites.md), including when later local work
has advanced. It never pushes or changes local source, and it refuses human
metadata edits and unexpected remote heads. Its synchronized status does not
validate later local work or complete remote review. Preserve known identities
and inspect actual state after an unverified mutation before deciding to retry.
A concurrent review-read failure alone does not require another push, PR creation,
or repeated builds when their inputs are unchanged.

## Inspect feedback and verify

Use `review inspect` after every PR creation or update. Follow the
[shared feedback rules](../SKILL.md#complete-review-and-handoff).
When findings need a reply, resolution, or review request, read
[the review workflow](reviews.md) before mutation. Prefer `review address`
for thread feedback on a checked, published candidate; it derives guards and
retains reply state for safe resolution recovery. Fix valid in-scope feedback,
prepare and revalidate, complete local review of the corrected candidate, and
publish, then reply with the reasoned change. Inspect remote feedback again for
the new head. Explain inapplicable
feedback before resolving it. Never silently resolve, bypass receipt guards,
or post routine progress/completion comments. Do not mutate actively coedited
PR metadata or threads: provider checks are not atomic compare-and-swap.

Finish with `verify --receipt-file <path>`.
Confirm no requested change remains uncommitted.
