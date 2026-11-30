---
title: HyperFrames agent skills
description: Pinned upstream HTML video authoring skills
---

The `repo-hyperframes` skill loads the full
[HyperFrames agent plugin release](https://github.com/heygen-com/hyperframes/releases/tag/v0.9.107)
on demand:

```sh
bazel run //.agents:write_hyperframes_skills
```

Bazel verifies the archive against the SHA-256 pin in `include.MODULE.bazel`.
The command copies the upstream skills and their assets into the ignored
`out/hyperframes/skills/` directory. The upstream [Apache 2.0 license](LICENSE)
applies.

Update the archive and [CLI pin](../../tools/package.json) together. The
upstream standalone launcher uses Node.js 22+ and npm. Set
`HYPERFRAMES_STANDALONE_CLI_VERSION` to the exact release in
`tools/package.json` to select the same version as the
[Bazel CLI](../../tools/hyperframes/README.md).
