## Context

The source tree at 2364e9a97 has 79 LFS paths. Tools outside Bazel also consume these paths.

## Decisions

Preserve paths and verify SHA-256 against the original pointer before switching. Use separate project writers as specified by the repository bucket change. Keep Git history and shared host configuration intact.

## Risks / Trade-offs

Missing mounts prevent access to uncached assets. Retain prior object keys so old revisions remain reproducible.

## Verification

The migration copied 79 files (101,746,296 bytes) with ten project roles.
Each local payload matched its original pointer and its mounted replacement.
Bazel http_file pins use the digest as a version because rclone only adds timestamps to
superseded versions. A new digest gets a new key. The upload command uses
a conditional PUT to prevent accidental replacement. Bazel verifies each requested download. Package targets preserve relative filenames in build outputs and runfiles. A local repository override can substitute an experiment without publishing it.
The read-only mount can cache a directory listing for several minutes.

The first bucket policy omitted the existing clients. A 403 on upload and
a failed mount listing exposed the missing IAM and policy coverage. A
policy-only recovery restored listing. Restoring the Terraform administrator
and granting IAM behind the prefix policy resolved refresh and uploads.
Both full Terraform plans subsequently reported no changes.

Final keys mirror the entire relative filename as a directory and repeat
the stem with the full SHA-256 before the last extension. After enforcing
conditional PUTs and suspending versioning, a second readback verified all
79 final objects against the source hashes. Cleanup targeted only the exact
version IDs of the superseded migration keys. The final inventory had 79
objects, no noncurrent versions and no delete markers.
