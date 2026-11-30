---
name: repo-hyperframes
description: Create, edit, preview, and render HyperFrames videos or slideshows in this repository, including Figma assets and Remotion migrations.
---

Run the pinned HyperFrames CLI from the repository root.

```sh
bazel run //tools/hyperframes -- --help
bazel run //tools/hyperframes -- lint /absolute/path/to/composition
```

Use absolute paths for composition directories and output files. See the
[tool README](../../README.md) for rendering prerequisites and an example.

Materialize the upstream guides when the task needs authoring guidance or a
specialized workflow.

```sh
bazel run //.agents:write_hyperframes_skills
```

Open the relevant `<name>/SKILL.md` under `out/hyperframes/skills/`. Start with
`hyperframes` for authoring and `hyperframes-cli` for command details. Use
`hyperframes-registry` for reusable components, `media-use` for assets and audio,
`figma` for design imports, `remotion-to-hyperframes` for migrations,
`reverse-any-video` to rebuild a reference video, `slideshow` for live decks,
and `style-sampling` for style-guided episodes.

Resolve supporting files relative to the materialized upstream skill. Use the
Bazel CLI for ordinary commands. If an upstream helper specifically needs the
standalone launcher, set `HYPERFRAMES_STANDALONE_CLI_VERSION` to the exact pin
in `tools/package.json`.
