## Why

Some release manifests contain several toolchains alongside the one project
a build needs. Syncing everything downloads unrelated sources.

## What Changes

Honor a submanifest's default groups and allow a BUILD overlay at a locked project.

## Capabilities

### Modified Capabilities

- `manifest-checkout` supports selected projects and project-local targets.

## Impact

Existing manifests without a group selection continue to include all projects.
