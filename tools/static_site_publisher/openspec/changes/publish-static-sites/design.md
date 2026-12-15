## Context

The server reads one startup object and polls a release pointer per host.

## Goals / Non-Goals

Publish the caller's artifacts with rclone. Keep hosting, image creation
and old release cleanup independent.

## Decisions

Use the caller's bucket manifest and rclone remote. Copy the startup
document to the config bucket. For content, require a configured hostname
and a rendered directory with a regular `index.html`. Reject symlinks.
Give each release a fresh ID. Write `current.json` last.

A local Hugo release test exposed missing Bazel runfiles when launching
rclone directly. The publisher now uses the repository's AL command
runner. A local rclone remote received all 7,517 files and the comparison
found no changes to their bytes. No live site upload was needed.

## Risks / Trade-offs

Failed copies can leave unreferenced release files. Previous releases
remain available for rollback. Concurrent publishes to one host use
the last successful pointer write.
