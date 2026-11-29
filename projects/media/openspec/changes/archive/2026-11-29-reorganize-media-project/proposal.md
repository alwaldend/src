## Why

The media project needs a general home for repository-owned media work. Reimu
Fumo is one production within that project and needs its own source directory.

## What Changes

- Rename `projects/renders` to `projects/media` and introduce the Media landing page.
- Move Fumo assets, evidence, and validation into `projects/media/reimu_fumo`.
- Keep one OpenSpec workspace at `projects/media/openspec`, including the
  existing Fumo change and its imported history.

## Capabilities

### Modified Capabilities

- `project-dns` updates the main-site landing route and preserves the legacy URL.

## Impact

Repository paths, Bazel labels, the project index, and landing page registration
move with their owners.
