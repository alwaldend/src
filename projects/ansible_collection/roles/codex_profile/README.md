---
title: Codex profile
description: Install a Codex configuration in a dedicated home directory
---

Set `codex_profile_directory` to an absolute path and
`codex_profile_config` to the rendered TOML. Run the role as the account that
will use Codex. The role creates the directory with mode `0700` and writes
`config.toml` with mode `0600`. Set `CODEX_HOME` to this directory to use it.
Supply provider credentials separately at runtime.
