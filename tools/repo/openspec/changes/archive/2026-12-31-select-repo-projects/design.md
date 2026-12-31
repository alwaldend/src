## Context

The standalone lock is generated from one pinned child manifest.

## Goals / Non-Goals

Allow a subset of projects without introducing a second manifest syntax.

## Decisions

Pass the child's default groups to Repo when generating the lock. Sync the
entire result and validate overlay placement against verified project paths.

## Risks / Trade-offs

An empty selection must fail lock validation. A project overlay changes
checkout contents, so its path and contents belong in the checkout identity.
