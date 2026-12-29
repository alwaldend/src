## Context

A directory watch detects a new name but misses a same-name replacement
of an unreadable file. Watching contents can block on pipes.

## Decisions

Test both in an isolated cache on one Bazel server.

## Risks / Trade-offs

Keep the normal cache path free of extra files and unnecessary rebuilds.

## Verification

A direct file watch failed on an unreadable regular file. A directory
watch alone selected source after an atomic replacement. A hidden repair
stamp now signals a managed replacement of a helper without owner read
permission. Normal installs keep only the binary. The same Bazel server
selected source and then the cached binary across three damage and
reinstall cycles. The named pipe fixture still fell back safely. A manual
permission-only change needs a one-time query with the directory cleared.
The documented override restored selection. Installer and lookup regression
tests and semantic lint passed.
