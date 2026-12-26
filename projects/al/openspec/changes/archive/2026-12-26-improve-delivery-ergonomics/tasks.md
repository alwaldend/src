## 1. Delivery behavior

- [x] 1.1 Extend the existing integration fixture before implementation to exercise combined publication, failed checks, and review-read failure with verification-only recovery.
- [x] 1.2 Add combined validation/publication and partial publication reporting; verify the delivery integration suite passes without weakening refusal cases.
- [x] 1.3 Document combined execution and pending verification; verify the CLI help and a representative structured result.

## 2. Delivery

- [x] 2.1 Prepare the reviewed candidate for guarded delivery after formatting, owner-local OpenSpec validation, package tests, repository quality, and semantic lint. Exact-commit validation and publication are recorded in the delivery receipt.

## Evidence

The new isolated Git cases passed before the full selected suite (32 tests).
They cover passing combined execution, failed checks, retained publication
identity after a review epoch failure, and verification-only recovery.
Affected-package semantic lint and strict OpenSpec validation passed. CLI help
exposes the explicit publication flags. The final delivery receipt under
`out/agent-ergonomics/` binds publication checks to the exact commit.

## 3. Forgejo publication inspection

- [x] 3.1 Exercise a pushed feature without a PR, a projected PR on a later page, conflicting identity or metadata, and incomplete API reads.
- [x] 3.2 Report branch and PR publication evidence with a bounded read-only command for the selected Forgejo remote. Keep mutation and review commands on their existing paths.

A live read on the repository origin found that listing every worktree's branch
overflowed the Git command output limit before the Forgejo request. Limiting the
HEAD-marker query to the attached ref preserved branch-change detection and let
the command report the absent feature branch and empty PR list. The isolated
recovery fixture includes 1,000 sibling refs, a fork with the same branch name,
a matching second-page PR, and HTTP, metadata and identity failures.

## 4. Check a reviewed Forgejo candidate

- [x] 4.1 Exercise accepted and stale candidates through the existing Git and Forgejo command fixture.
- [x] 4.2 Implement opt-in pre-push and publication checks, preserve recovery and document the workflow in the delivery skill with an evaluation case.
- [x] 4.3 Verify the CLI, integration tests, skill package and offline evaluation configuration.

The new fixture first failed on the missing CLI flags. The delivery suite
then passed with the checks enabled. The fixture uses local Git and a
read-only Forgejo transport. The regenerated delivery reference matched
its source on two consecutive runs.

## Current behavior at archive

Forgejo recovery tests support inspection, publication checks and retained
verification evidence. Unified delivery retired validate --publish.
