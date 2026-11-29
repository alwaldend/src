## Decisions

Create an empty repository in the authenticated account's namespace.
The first push establishes `master` as the default branch. Internal
visibility provides broad read access to non-external users.
GitLab Community Edition branch protection allows Maintainers to push and merge
into `master` and disables force pushes. Set the custom CI configuration path
relative to the repository root.

Read the course group's effective membership by full path. Grant direct
Reporter membership only to active Maintainers and Owners.
