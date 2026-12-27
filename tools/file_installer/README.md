---
title: File installer
description: CLI tool to install files
languages:
  - go
  - bzl
tags:
  - bzl_rules
---

## Directory and archive installation

`//tools/file_installer` accepts `install --target DIRECTORY SOURCE...`. A
directory source creates symlinks to its files. Reinstalling an identical
link succeeds, while a conflicting destination reports an error. Traversal
skips a destination nested inside the source and accepts up to 128 directory
levels. A tar source requires an existing destination directory. Each regular
archive entry is staged beside its destination and replaced after the write
completes. Replacing a regular file retains its permissions. New files use the
archive mode subject to the process umask. An interrupted installation can be
retried.

## Standalone executable installation

`//tools/file_installer/cmd/install_binary` copies a regular executable to a
private temporary sibling, sets mode 0755, and atomically replaces the installed
command. Repeat `--source` and `--name` to install multiple executables. The
installer pairs them in order and rejects unequal counts before writing.
If a later copy fails, completed replacements remain in place. The default destination is
`~/.local/bin` for shell commands and `~/.cache/alwaldend/tools` with
`--cache`. An explicit `--directory` takes precedence in both modes.
Missing or invalid sources leave an existing installation unchanged.

`//tools/al:install` updates the shell command. The [local tools](../local_tools/README.md)
macro supplies the source, command name and cache settings for Bazel helpers.
Both modes copy only the executable. Host installation requires explicit
authority. Use an isolated directory for validation.
