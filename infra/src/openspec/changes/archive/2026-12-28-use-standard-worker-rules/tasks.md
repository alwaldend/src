## 1. Standard worker rules

- [x] 1.1 Check archive integrity, module regeneration and selected source files.

## Verification

Both archives built using the existing SRI hashes. Two module generator runs produced the same file. Bazel resolved the module graph with no lockfile updates. The worker packaged the same node files as the previous image.
