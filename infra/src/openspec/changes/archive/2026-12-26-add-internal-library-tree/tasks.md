## 1. Integration

- [x] 1.1 Define the internal library boundary and integrate docs and visibility; verify the site and repository quality checks.
- [x] 1.2 Move the X SDK integration and generate its client as a build artifact; verify SDK and uploader E2E checks and the absence of generated client source in Git.

## Archive review

internal/README.md defines nonpublic library boundaries and excludes product
releases and landings. internal/x_sdk generates the first client under that
policy.
