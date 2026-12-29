---
title: Mozilla Firefox
description: Firefox for the Kubernetes Desktop browser image
---

This package pins the stable amd64 Firefox DEB from
[Mozilla's APT repository](https://support.mozilla.org/en-US/kb/manually-install-firefox-linux).
Bazel verifies the DEB and exposes its data archive to the browser's OCI layer.

For security updates, verify Mozilla's
[signed release metadata](https://packages.mozilla.org/apt/dists/mozilla/InRelease)
and the checksum of the [amd64 index](https://packages.mozilla.org/apt/dists/mozilla/main/binary-amd64/Packages).
Use the `firefox` entry's filename and SHA-256 to update the URL and SRI
digest together in `include.MODULE.bazel`.
