## 1. Git source selection

- [x] 1.1 Cover the module override failure in a regression prompt and correct the skill.
- [x] 1.2 Verify the advice against Bazel and validate the skill and evaluation configuration.

## Verification

With a missing local Git remote and the repository contents cache disabled,
Bazel 8.7.0, 9.3.1 and 10.0.0rc4 all built an unrelated target with
`git_repository`, with and without a BUILD overlay. The direct consumer
attempted to fetch. With `bazel_dep` and `git_override`, even the unrelated
target attempted to fetch.

The skill, discovery, routing and offline evaluation configuration passed
validation. No live model evaluation ran.
