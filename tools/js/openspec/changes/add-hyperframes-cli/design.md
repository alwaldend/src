## Context

The tools pnpm workspace already supplies Bazel launchers for npm command-line
programs and uses pinned Node 24. Skill discovery already supports materializing
unchanged skill directories from checksum-pinned archives.

## Decisions

- Pin the npm CLI and the official agent plugin archive to the same upstream
  release. Keep npm lifecycle scripts disabled and retain the published license.
- Expose the upstream entry point through the generated Bazel npm binary.
  Local rendering uses FFmpeg and a browser supplied by the caller.
- Check in one repository skill for CLI usage and upstream workflow routing.
  Use the existing skill writer to materialize the pinned upstream scripts,
  references, and assets into an ignored directory when needed.

## Risks / Trade-offs

Review the lockfile for unrelated dependency changes. After updating either
pin, validate the Bazel launcher, discovery entry, and materialized skill bundle.
