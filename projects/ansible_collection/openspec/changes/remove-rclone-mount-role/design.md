## Decisions

Remove the role package from automatic collection discovery. Keep the
pinned rclone client available to Bazel fetches and project uploads.

## Risks

A caller outside the repository importing this role must migrate before
updating. The repository has no such caller.
