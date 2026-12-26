## Context

A read-only host mount serves all worktrees. Only an uncached fetch
requires the mount.

## Decisions

Use Bazel's http_file rule with a file URL and SHA-256. Projects declare
uploads alongside private outputs. For local files, the project declares
its AppRole and the macro supplies the matching Vault path and AL
configuration. Snapshot the input before hashing so concurrent edits
cannot change the bytes during transfer. Fixed outputs use explicit
AL configurations. The generic macro has no writer
identity or Vault path. Storage grants remain with infrastructure owners.

The repository-specific macro prefixes the supplied path with the bucket,
`src/` and the declaring package. This keeps object names independent of
authentication. Generic rclone uploads preserve the destination verbatim.

## Risks / Trade-offs

A digest prevents changed content from entering a build. Cached private
files may remain after unmounting. Restrict workspace and cache access.
