## Decisions

Use the authenticated account's namespace and import the public
`alwaldend/src` GitHub repository once, preserving its `master` default
branch. Internal visibility provides broad read access to non-external users.
GitLab Community Edition branch protection allows Maintainers to push and merge
into `master` and disables force pushes. Set the custom CI configuration path
relative to the repository root.

Resolve the course group by its full path and share the project with it.
Reporter is the maximum role conferred by this share.
