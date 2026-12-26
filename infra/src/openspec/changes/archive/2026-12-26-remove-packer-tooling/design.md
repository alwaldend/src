## Context

Images was the only caller of the Packer rules and plugins.

## Goals / Non-Goals

Keep unrelated toolchains and existing base image pins unchanged.

## Decisions

Retire the complete ruleset and its release configuration together.
Place a reusable Go command in tools/yc_image. The caller supplies the disk,
family, storage bucket and object prefix. Reuse the pinned AWS CLI and JWT
library. The command accepts no infrastructure-specific credentials in
arguments and has no dependency on the Images package.

## Risks / Trade-offs

Check the generated module, repository quality suite and surviving callers
for references to deleted packages.
