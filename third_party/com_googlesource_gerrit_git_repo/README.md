---
title: Android Repo
description: Git client for multi-repository Android manifests
---

[Repo](https://gerrit.googlesource.com/git-repo/) manages Android source
checkouts. The dependency uses the checksum-pinned release tag archive from
the [GerritCodeReview mirror](https://github.com/GerritCodeReview/git-repo/tags).
Compare the extracted tree with the upstream stable tag when updating it.

The archive has no Git metadata for Repo itself. The packaging patch skips
the client's branch and update checks in that case. Manifest and project
fetches still use the upstream sync implementation.
