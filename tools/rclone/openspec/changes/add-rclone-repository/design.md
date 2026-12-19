## Context

A read-only host mount serves all worktrees. Only an uncached fetch
requires the mount.

## Decisions

Use Bazel's http_file rule with a file URL and SHA-256. Projects declare
uploads alongside private outputs. Each caller supplies a nonempty list
of AL configurations selecting its project AppRole, temporary rclone
configuration and storage credentials. The generic macro has no writer
identity or Vault path. Storage grants remain with infrastructure owners.

The repository-specific macro prefixes the supplied path with the bucket,
`src/` and the declaring package. This keeps object names independent of
authentication. Generic rclone uploads preserve the destination verbatim.

## Risks / Trade-offs

A digest prevents changed content from entering a build. Cached private
files may remain after unmounting. Restrict workspace and cache access.
