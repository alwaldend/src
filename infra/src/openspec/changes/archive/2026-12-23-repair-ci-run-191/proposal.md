## Why

Forgejo run 191 failed three repository tests. Git also emitted an initial
branch warning while preparing the detached checkout.

## What Changes

- Set the initial branch for the workflow checkout step.
- Restore Gazelle convergence for the four affected Go packages.
- Approve the reviewed scanner false positives at exact source coordinates.

## Impact

Repository CI and its root Gazelle and TruffleHog checks are affected. The
workflow keeps its existing event revision and job triggers. The checkout
policy uses the companion rules_trufflehog change.
