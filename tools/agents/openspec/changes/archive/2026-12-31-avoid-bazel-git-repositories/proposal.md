## Why

A transient archive error can lead to a duplicate Git pin outside the
dependency's existing lock workflow.

## What Changes

Guide dependency selection toward existing locks and verified archives.
Add an evaluation for the Git fallback and its caching rationale.

## Impact

This updates guidance for new dependencies without migrating existing packages.
