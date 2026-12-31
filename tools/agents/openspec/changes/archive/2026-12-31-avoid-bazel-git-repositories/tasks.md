## 1. Dependency guidance

- [x] 1.1 Add a regression prompt and document Git selection and caching.
- [x] 1.2 Validate the skill package and evaluation configuration.

## Verification

The skill package, discovery, routing and offline Promptfoo validation passed.
The new case covers an archive rate limit and an existing release manifest.
No live model evaluation ran. In a separate Bazel fixture with the repository
contents cache disabled and an absent Git remote, an unrelated target built.
Only the direct consumer tried to fetch the repository.
