## Context

A module can serve several images even if one image targets a specific
infrastructure deployment.

## Decisions

Keep the reusable module and miscellaneous image outputs together.
The infrastructure image owns its deployment settings. Keep the flake
independent of Bazel so contributors can inspect it offline. Use the
existing documentation, skill discovery and evaluation rules.

## Risks / Trade-offs

The empty outputs establish an entry point. The first module or image
will need tests for its behavior. Offline skill validation checks the
evaluation setup without judging model answers.
