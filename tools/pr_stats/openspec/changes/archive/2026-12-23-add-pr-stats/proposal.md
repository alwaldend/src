## Why

Repository maintainers need a weekly view of pull request activity on the
alwaldend/src Forgejo repository and other repositories.

## What Changes

- Add a CLI that reads paginated pull requests from Forgejo and GitHub.
- Generate a standalone HTML report using the site's shared application theme.
- Produce and verify a week-over-week report from the live src repository.

## Capabilities

- `pr-statistics` reports weekly pull request activity from a forge repository.

## Impact

Adds a Bazel developer tool. The report is written to standard output.
