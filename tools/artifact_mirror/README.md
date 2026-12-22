---
title: Artifact mirror
description: Stage pinned Helm charts and OCI images and publish them to Forgejo or Docker Hub
---

`//tools/artifact_mirror` reads a JSON inventory of Helm chart archives,
OCI images or both. It verifies staged digests before publishing and verifies the
destination after copying. OCI copies preserve multi-platform indexes.

[![Actor pulls from GitHub Releases and GHCR, authenticates with Vault, and pushes charts and images to Forgejo](assets/transfer.svg)](assets/transfer.svg)

```sh
bazel run //tools/artifact_mirror -- pull --inventory /absolute/path/artifacts.json
bazel run //tools/artifact_mirror -- push --inventory /absolute/path/artifacts.json --owner ORGANIZATION
```

Direct invocations use `helm` and `oras` from `PATH`. Override either with
`--helm` or `--oras`. The default staging directory is `out/artifact-mirror`.
Push uses `FORGEJO_HOST` and `FORGEJO_API_TOKEN` from its caller. Use
`push --pull` to stage the pinned artifacts and publish them in one invocation.

The caller supplies the pinned tools, inventory and Forgejo login.
Chart-only transfers use Helm to download archives and the Forgejo Helm
API to publish them. Image-only transfers use ORAS to copy OCI indexes.

For a locally built image, pass `push --layout PATH` with a single-image
inventory and omit `--pull`. ORAS selects the manifest by its pinned digest,
so the layout needs no tag. The mirror checks that digest before login and
verifies the published tag after copying.

For a release with multiple tags, set `tags` to an array of fully qualified
references in the image entry and omit `repository` and `tag`. Each publisher
selects all matching references for its registry and verifies each against
the same digest. An empty selection or an unexpected owner fails before login.

For Docker Hub, add `--dockerhub` to a local layout push. The repository
must match `docker.io/OWNER/NAME`. The Images configuration supplies
`DOCKER_USERNAME` and `DOCKER_PASSWORD` from the writer record. ORAS reads
the token on stdin and uses a temporary registry configuration.
