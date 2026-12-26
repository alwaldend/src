## 1. Repair repository checks

- [x] 1.1 Verify the Buildifier, ComfyUI, and Git history fixes with their
      failing targets from run 38.
- [x] 1.2 Validate the repository, Ansible collection, and scanner OpenSpec changes.
- [x] 1.3 Verify the CI command shuts down each workspace's Bazel server after
      both phases, including after a failed phase.

## Current behavior at archive

tools/ci attempts every root phase, then shuts down Bazel on Forgejo and
propagates errors. Independent workspace execution has been retired.
