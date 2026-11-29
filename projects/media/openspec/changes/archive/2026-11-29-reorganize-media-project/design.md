## Context

The current Renders project combines a project landing and workspace with
Fumo-specific content and verification.

## Decisions

- Use `projects/media` for the project and its single OpenSpec workspace.
  Put the Fumo README, assets, and verification package under `reimu_fumo/`.
- Update live labels, paths, and migration navigation. Preserve imported
  source snapshots, historical source paths, and exact asset bytes.
- Publish the landing and documentation under their new Media URLs. Use
  Hugo aliases for the former URLs.
